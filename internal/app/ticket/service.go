// Package ticket arma el comprobante del vehículo y registra cada impresión.
// El importe sale del cobro YA registrado: el papel nunca recalcula precios.
package ticket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	dticket "github.com/4lcyon3/ezparking/internal/domain/ticket"
)

// Prints es el puerto mínimo del historial: el caso de uso no necesita saber
// cómo se persiste ni cómo se calcula el correlativo.
type Prints interface {
	Count(ctx context.Context, stayID int64) (int, error)
	Insert(ctx context.Context, p *dticket.Print) error
	List(ctx context.Context, stayID int64) ([]dticket.Print, error)
}

type Renderer interface {
	Render(d dticket.Document, number int, reason string, f dticket.Format, at time.Time) ([]byte, error)
}

// TicketSink amplía el sumidero de exportación con la apertura de la carpeta.
type TicketSink interface {
	ports.ExportSink
	OpenDir() error
}

type Deps struct {
	Stays        ports.StayRepository
	Types        ports.VehicleTypeRepository
	Payments     ports.PaymentRepository
	Methods      ports.PaymentMethodRepository
	Installation ports.InstallationRepository
	Profile      ports.ProfileAdmin
	Prints       Prints
	Renderer     Renderer
	Sink         TicketSink
	Audit        ports.AuditWriter
	Tx           ports.Tx
	Clock        ports.Clock
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

// Detail es la ficha completa del vehículo: sirve tanto al cuadro flotante
// como al diálogo de impresión. Una sola consulta, una sola verdad.
func (s *Service) Detail(ctx context.Context, stayID int64) (dticket.Document, error) {
	st, err := s.d.Stays.GetByID(ctx, stayID)
	if err != nil {
		return dticket.Document{}, err
	}
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return dticket.Document{}, err
	}
	now := s.d.Clock.Now().UTC()
	loc := prof.Location()

	typeName, iconKey := "", ""
	if vt, err := s.d.Types.Get(ctx, st.VehicleTypeID); err == nil && vt != nil {
		typeName, iconKey = vt.Name, vt.IconKey
	}

	doc := dticket.Document{
		StayID: st.ID, Ticket: st.TicketCode, Plate: string(st.Plate),
		VehicleType: typeName, IconKey: iconKey, Description: st.Description,
		EntryAt: st.EntryAt, CoverageUntil: st.CoverageUntil,
		Quantity:  st.QuantityContracted,
		Occupancy: string(st.Occupancy), Financial: string(st.Financial),
		Incident: string(stay.DeriveIncident(st, now)),
		ExitAt:   st.ExitAt, ExitMode: st.ExitMode, Operator: st.Operator,
		Currency: string(prof.Currency), Digits: prof.MinorDigits,
		Timezone: prof.Timezone, Location: loc, GeneratedAt: now,
	}
	doc.HasCoverage = st.CoverageUntil.After(st.EntryAt)

	end := now
	if st.ExitAt != nil {
		end = *st.ExitAt
	}
	doc.DurationSeconds = int64(end.Sub(st.EntryAt).Seconds())

	if snap, err := parseSnapshot(st.TariffSnapshotJSON); err == nil {
		doc.SchemeName = snap.name
		doc.SchemeVersion = snap.version
	}

	// El nombre del negocio es decorativo en el papel: si no se puede leer,
	// el comprobante igual se emite con la marca de la aplicación.
	if b, err := s.d.Profile.Business(ctx); err == nil {
		doc.Business = dticket.Business{
			Name: b.Name, Document: b.Document, Address: b.Address, Phone: b.Phone,
		}
	}

	if ch, id, err := s.d.Payments.GetActiveCharge(ctx, st.ID); err == nil && ch != nil {
		p := &dticket.Payment{
			ID: id, TariffMinor: int64(ch.TariffMinor),
			TotalMinor: int64(ch.Total()), Method: s.methodName(ctx, ch.MethodID),
			Reference: ch.Reference, Operator: ch.Operator, PaidAt: ch.CutoffAt,
			Lines: make([]dticket.Line, 0, len(ch.Penalties)),
		}
		var pen int64
		for _, l := range ch.Penalties {
			pen += int64(l.AmountMinor)
			p.Lines = append(p.Lines, dticket.Line{Name: l.NameSnapshot, AmountMinor: int64(l.AmountMinor)})
		}
		p.PenaltiesMinor = pen
		doc.Payment = p
	}

	prints, err := s.d.Prints.List(ctx, st.ID)
	if err != nil {
		return dticket.Document{}, err
	}
	doc.Prints = prints
	doc.PrintCount = len(prints)
	return doc, nil
}

type PrintInput struct {
	StayID   int64
	Format   string
	Reason   string
	Operator string
}

type PrintResult struct {
	Path       string
	Filename   string
	Number     int
	PrintCount int
	Reason     string
}

// Print genera el archivo, lo registra y lo abre. El orden importa: primero el
// PDF y después el asiento, para que el contador nunca cuente una impresión
// que no produjo papel. Si el registro falla, el archivo queda en la carpeta y
// el contador intacto: reintentar es seguro.
func (s *Service) Print(ctx context.Context, in PrintInput) (PrintResult, error) {
	format, ok := dticket.ParseFormat(in.Format)
	if !ok {
		return PrintResult{}, dticket.ErrFormatInvalid
	}
	doc, err := s.Detail(ctx, in.StayID)
	if err != nil {
		return PrintResult{}, err
	}
	number := doc.NextNumber()
	reason := strings.TrimSpace(in.Reason)
	if err := dticket.ValidateReason(number, reason); err != nil {
		return PrintResult{}, err
	}
	if number == 1 {
		reason = ""
	}

	now := s.d.Clock.Now().UTC()
	operator := strings.TrimSpace(in.Operator)

	data, err := s.d.Renderer.Render(doc, number, reason, format, now)
	if err != nil {
		return PrintResult{}, fmt.Errorf("componer el ticket: %w", err)
	}
	name := fmt.Sprintf("ticket-%s-%s-n%d.pdf",
		doc.Ticket, now.Format("20060102-150405.000"), number)
	path, err := s.d.Sink.Save(name, data)
	if err != nil {
		return PrintResult{}, fmt.Errorf("guardar el ticket: %w", err)
	}

	rec := &dticket.Print{
		StayID: in.StayID, Format: format, Reason: reason,
		Operator: operator, PrintedAt: now,
	}
	err = s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Prints.Insert(c, rec); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: operator, Operation: "TICKET_IMPRIMIR",
			Entity: "stays", EntityID: in.StayID,
			AfterJSON: encode(map[string]any{
				"ticket": doc.Ticket, "placa": doc.Plate, "numero": rec.Number,
				"formato": string(format), "motivo": reason, "archivo": name,
				"reimpresion": number > 1,
			}),
			Description: fmt.Sprintf("Impresión Nº %d de %s", rec.Number, doc.Ticket),
		})
	})
	if err != nil {
		return PrintResult{}, err
	}

	// Abrir el archivo es la última acción y su fallo no invalida el registro:
	// el papel ya existe y el operador puede abrirlo desde la carpeta.
	_ = s.d.Sink.Open(path)

	return PrintResult{
		Path: path, Filename: name, Number: rec.Number,
		PrintCount: number, Reason: reason,
	}, nil
}

func (s *Service) OpenFile(ctx context.Context, path string) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("no hay archivo que abrir")
	}
	return s.d.Sink.Open(path)
}

func (s *Service) OpenFolder(ctx context.Context) error { return s.d.Sink.OpenDir() }

func (s *Service) methodName(ctx context.Context, id int64) string {
	if id == 0 {
		return ""
	}
	list, err := s.d.Methods.List(ctx)
	if err != nil {
		return ""
	}
	for _, m := range list {
		if m.ID == id {
			return m.Name
		}
	}
	return ""
}

type snapshotInfo struct {
	name    string
	version int
}

func parseSnapshot(raw string) (snapshotInfo, error) {
	var v struct {
		SchemeName string `json:"scheme_name"`
		Version    int    `json:"version"`
	}
	if err := jsonUnmarshal(raw, &v); err != nil {
		return snapshotInfo{}, err
	}
	if v.SchemeName == "" {
		return snapshotInfo{}, domain.ErrTariffVersionInvalid
	}
	return snapshotInfo{name: v.SchemeName, version: v.Version}, nil
}

func jsonUnmarshal(raw string, v any) error { return json.Unmarshal([]byte(raw), v) }

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
