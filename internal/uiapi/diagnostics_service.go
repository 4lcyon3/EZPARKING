package uiapi

import (
	"context"
	"time"

	appdiagnostics "github.com/4lcyon3/ezparking/internal/app/diagnostics"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

type DiagnosticsService struct{ svc *appdiagnostics.Service }

func NewDiagnosticsService(s *appdiagnostics.Service) *DiagnosticsService {
	return &DiagnosticsService{svc: s}
}

type SupportContactDTO struct {
	PageURL     string `json:"pageUrl"`
	HasPage     bool   `json:"hasPage"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Hours       string `json:"hours"`
	HasContacts bool   `json:"hasContacts"`
	Stale       bool   `json:"stale"`
	Vendor      string `json:"vendor"`
	Version     string `json:"version"`
}

type SupportPackageDTO struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	SizeBytes int64  `json:"sizeBytes"`
	CreatedAt string `json:"createdAt"`
}

type SupportReportDTO struct {
	Path     string `json:"path"`
	Filename string `json:"filename"`
	Entries  int    `json:"entries"`
}

type LogEntryDTO struct {
	At      string            `json:"at"`
	Level   string            `json:"level"`
	Source  string            `json:"source"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields"`
}

type LogFileDTO struct {
	Name      string `json:"name"`
	SizeBytes int64  `json:"sizeBytes"`
	Modified  string `json:"modified"`
}

type DiagnosticsOverviewDTO struct {
	Version    string       `json:"version"`
	Vendor     string       `json:"vendor"`
	Timezone   string       `json:"timezone"`
	Dir        string       `json:"dir"`
	Files      []LogFileDTO `json:"files"`
	TotalBytes int64        `json:"totalBytes"`
	Errors     int          `json:"errors"`
	Warnings   int          `json:"warnings"`
	Infos      int          `json:"infos"`
	LastAt     string       `json:"lastAt"`
}

type ClientErrorDTO struct {
	Level   string `json:"level"`
	Source  string `json:"source"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (s *DiagnosticsService) Contact() (SupportContactDTO, error) {
	ctx := context.Background()
	c := s.svc.Contact(ctx)
	ov, err := s.svc.Overview(ctx)
	if err != nil {
		return SupportContactDTO{}, err
	}
	return SupportContactDTO{
		PageURL: c.PageURL, HasPage: c.HasPage,
		Email: c.Email, Phone: c.Phone, Hours: c.Hours,
		HasContacts: c.HasContacts, Stale: c.Stale,
		Vendor: ov.Vendor, Version: ov.Version,
	}, nil
}

func (s *DiagnosticsService) OpenSupportPage() error {
	return s.svc.OpenSupportPage(context.Background())
}

func (s *DiagnosticsService) Packages() ([]SupportPackageDTO, error) {
	rows, err := s.svc.Packages(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]SupportPackageDTO, 0, len(rows))
	for _, p := range rows {
		out = append(out, SupportPackageDTO{
			Name: p.Name, Path: p.Path, SizeBytes: p.SizeBytes,
			CreatedAt: p.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return out, nil
}

func (s *DiagnosticsService) CreateReport(note string, operator string) (SupportReportDTO, error) {
	res, err := s.svc.Export(context.Background(), note, 500, operator)
	if err != nil {
		return SupportReportDTO{}, err
	}
	return SupportReportDTO{Path: res.Path, Filename: res.Filename, Entries: res.Entries}, nil
}

func (s *DiagnosticsService) OpenReport(path string) error {
	return s.svc.OpenPackage(context.Background(), path)
}

func (s *DiagnosticsService) RemoveReport(name, operator string) error {
	return s.svc.RemovePackage(context.Background(), name, operator)
}

func (s *DiagnosticsService) OpenFolder() error {
	return s.svc.OpenFolder(context.Background())
}

func (s *DiagnosticsService) OpenLogsFolder() error {
	return s.svc.OpenLogsFolder(context.Background())
}

func (s *DiagnosticsService) Overview() (DiagnosticsOverviewDTO, error) {
	ov, err := s.svc.Overview(context.Background())
	if err != nil {
		return DiagnosticsOverviewDTO{}, err
	}
	out := DiagnosticsOverviewDTO{
		Version: ov.Version, Vendor: ov.Vendor, Timezone: ov.Timezone, Dir: ov.Dir,
		Files:      make([]LogFileDTO, 0, len(ov.Files)),
		TotalBytes: ov.TotalBytes,
		Errors:     ov.Counts["ERROR"], Warnings: ov.Counts["WARN"], Infos: ov.Counts["INFO"],
	}
	for _, f := range ov.Files {
		out.Files = append(out.Files, LogFileDTO{
			Name: f.Name, SizeBytes: f.SizeBytes, Modified: f.Modified.UTC().Format(time.RFC3339),
		})
	}
	if !ov.LastAt.IsZero() {
		out.LastAt = ov.LastAt.UTC().Format(time.RFC3339)
	}
	return out, nil
}

func (s *DiagnosticsService) Entries(level, query string, limit int) ([]LogEntryDTO, error) {
	rows, err := s.svc.Entries(context.Background(), level, query, limit)
	if err != nil {
		return nil, err
	}
	out := make([]LogEntryDTO, 0, len(rows))
	for _, e := range rows {
		out = append(out, LogEntryDTO{
			At: e.At.UTC().Format(time.RFC3339), Level: e.Level, Source: e.Source,
			Code: e.Code, Message: e.Message, Fields: e.Fields,
		})
	}
	return out, nil
}

func (s *DiagnosticsService) ReportClient(r ClientErrorDTO) error {
	s.svc.ReportClient(context.Background(), r.Level, r.Source, r.Code, r.Message)
	return nil
}

var errorLog ports.LogSink

func SetErrorSink(sink ports.LogSink) { errorLog = sink }

func LogBoot(sink ports.LogSink, version, vendor string) {
	if sink == nil {
		return
	}
	sink.Write(ports.LogEntry{
		Level: "INFO", Source: "backend", Message: "ezparking iniciado",
		Fields: map[string]string{"version": version, "vendor": vendor},
	})
}
