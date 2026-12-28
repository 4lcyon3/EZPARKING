package ticket_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/4lcyon3/ezparking/internal/domain/ticket"
)

func TestFormatosValidos(t *testing.T) {
	for _, in := range []string{"T58", "t80", " a4 "} {
		if _, ok := ticket.ParseFormat(in); !ok {
			t.Fatalf("formato %q debía aceptarse", in)
		}
	}
	for _, in := range []string{"", "carta", "T57"} {
		if _, ok := ticket.ParseFormat(in); ok {
			t.Fatalf("formato %q debía rechazarse", in)
		}
	}
	if ticket.Format58.WidthMM() != 58 || ticket.Format80.WidthMM() != 80 || ticket.FormatA4.WidthMM() != 210 {
		t.Fatal("anchos de papel incorrectos")
	}
}

func TestMotivoObligatorioSoloEnReimpresion(t *testing.T) {
	if err := ticket.ValidateReason(1, ""); err != nil {
		t.Fatalf("la primera impresión no exige motivo: %v", err)
	}
	if err := ticket.ValidateReason(2, ""); !errors.Is(err, ticket.ErrReasonRequired) {
		t.Fatalf("reimpresión sin motivo: %v", err)
	}
	if err := ticket.ValidateReason(3, "  ab "); !errors.Is(err, ticket.ErrReasonRequired) {
		t.Fatalf("motivo corto: %v", err)
	}
	if err := ticket.ValidateReason(2, "Ticket extraviado"); err != nil {
		t.Fatalf("motivo válido rechazado: %v", err)
	}
	if err := ticket.ValidateReason(2, strings.Repeat("x", 201)); !errors.Is(err, ticket.ErrReasonTooLong) {
		t.Fatalf("motivo largo: %v", err)
	}
}

func TestDocumentoDerivaEstadoDeImpresion(t *testing.T) {
	d := ticket.Document{}
	if d.NextNumber() != 1 || d.ReasonRequired() {
		t.Fatal("sin impresiones la siguiente es la 1 y no exige motivo")
	}
	if d.Title() != "COMPROBANTE DE INGRESO" {
		t.Fatalf("título sin cobro: %s", d.Title())
	}
	d.PrintCount = 2
	d.Payment = &ticket.Payment{ID: 7}
	if d.NextNumber() != 3 || !d.ReasonRequired() {
		t.Fatal("con dos impresiones la siguiente es la 3 y exige motivo")
	}
	if d.Title() != "COMPROBANTE DE PAGO" {
		t.Fatalf("título con cobro: %s", d.Title())
	}
}
