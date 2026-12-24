package diagnostics

import (
	"context"
	"net/url"
	"regexp"
	"strings"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

const (
	SupportPageURL      = "" // p. ej. "https://tudominio.com/soporte"
	SupportDirectoryURL = "" // p. ej. "https://tudominio.com/soporte/contacto.json"
)

type Contact struct {
	PageURL     string
	HasPage     bool
	Email       string
	Phone       string
	Hours       string
	HasContacts bool
	Stale       bool
}

// DirectorySource es el puerto de lectura del directorio publicado.
type DirectorySource interface {
	Fetch(ctx context.Context) (ports.SupportContact, error)
}

// SetDirectorySource se llama una vez en el arranque, igual que SetErrorSink.
var directory DirectorySource

func SetDirectorySource(d DirectorySource) { directory = d }

func (s *Service) contactInfo(ctx context.Context) Contact {
	out := Contact{}
	if u, ok := httpsURL(SupportPageURL); ok {
		out.PageURL, out.HasPage = u, true
	}
	if directory == nil {
		return out
	}
	got, err := directory.Fetch(ctx)
	if err != nil {
		return out
	}
	out.Email = safeEmail(got.Email)
	out.Phone = safePhone(got.Phone)
	out.Hours = safeText(got.Hours, 120)
	out.Stale = got.Stale
	out.HasContacts = out.Email != "" || out.Phone != ""
	return out
}

// OpenSupportPage abre la landing en el navegador del sistema.
func (s *Service) OpenSupportPage(ctx context.Context) error {
	u, ok := httpsURL(SupportPageURL)
	if !ok {
		return nil
	}
	return s.d.Support.OpenURL(u)
}

func httpsURL(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "", false
	}
	return u.String(), true
}

var emailRe = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)

// Los valores remotos acaban en un href mailto:/tel:. Se validan con forma
// estricta para que una respuesta manipulada no pueda inyectar otro esquema.
func safeEmail(v string) string {
	v = strings.TrimSpace(v)
	if len(v) > 254 || !emailRe.MatchString(v) {
		return ""
	}
	return v
}

func safePhone(v string) string {
	v = strings.TrimSpace(v)
	if len(v) < 6 || len(v) > 24 {
		return ""
	}
	for _, r := range v {
		if !(r >= '0' && r <= '9') && r != '+' && r != ' ' && r != '-' && r != '(' && r != ')' {
			return ""
		}
	}
	return v
}

func safeText(v string, max int) string {
	v = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, strings.TrimSpace(v))
	if len(v) > max {
		v = v[:max]
	}
	return v
}
