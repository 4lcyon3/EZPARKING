package platform

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

const (
	contactCacheName = "contacto-soporte.json"
	contactTTL       = 24 * time.Hour
	contactTimeout   = 6 * time.Second
	contactMaxBytes  = 8 << 10
)

// SupportDirectory lee los datos de contacto publicados en la página de
// soporte. La aplicación no los compila: los pide, los valida y los cachea en
// la carpeta de datos. Sin red, sirve la última copia conocida.
type SupportDirectory struct {
	URL string // endpoint https que devuelve el JSON de contacto
}

type contactCache struct {
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Hours     string    `json:"hours"`
	FetchedAt time.Time `json:"fetchedAt"`
}

func (SupportDirectory) cachePath() string {
	dir, err := DataDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, contactCacheName)
}

func (d SupportDirectory) readCache() (contactCache, bool) {
	path := d.cachePath()
	if path == "" {
		return contactCache{}, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return contactCache{}, false
	}
	var c contactCache
	if err := json.Unmarshal(b, &c); err != nil {
		return contactCache{}, false
	}
	return c, true
}

func (d SupportDirectory) writeCache(c contactCache) {
	path := d.cachePath()
	if path == "" {
		return
	}
	b, err := json.Marshal(c)
	if err != nil {
		return
	}
	_ = os.WriteFile(path, b, 0o600)
}

// Fetch nunca bloquea la interfaz más de unos segundos ni devuelve error por
// falta de red: sin contacto disponible devuelve el valor cero, y la interfaz
// ofrece abrir la página de soporte.
func (d SupportDirectory) Fetch(ctx context.Context) (ports.SupportContact, error) {
	raw := strings.TrimSpace(d.URL)
	if raw == "" {
		return ports.SupportContact{}, nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return ports.SupportContact{}, nil
	}

	cached, hasCache := d.readCache()
	if hasCache && time.Since(cached.FetchedAt) < contactTTL {
		return toContact(cached, false), nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return staleOrEmpty(cached, hasCache), nil
	}
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: contactTimeout}
	res, err := client.Do(req)
	if err != nil {
		return staleOrEmpty(cached, hasCache), nil
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return staleOrEmpty(cached, hasCache), nil
	}

	body, err := io.ReadAll(io.LimitReader(res.Body, contactMaxBytes))
	if err != nil {
		return staleOrEmpty(cached, hasCache), nil
	}
	var incoming contactCache
	if err := json.Unmarshal(body, &incoming); err != nil {
		return staleOrEmpty(cached, hasCache), nil
	}
	if incoming.Email == "" && incoming.Phone == "" {
		// Una respuesta vacía no reemplaza una copia útil ya conocida.
		return staleOrEmpty(cached, hasCache), nil
	}
	incoming.FetchedAt = time.Now().UTC()
	d.writeCache(incoming)
	return toContact(incoming, false), nil
}

func staleOrEmpty(c contactCache, ok bool) ports.SupportContact {
	if !ok || (c.Email == "" && c.Phone == "") {
		return ports.SupportContact{}
	}
	return toContact(c, true)
}

func toContact(c contactCache, stale bool) ports.SupportContact {
	return ports.SupportContact{
		Email: c.Email, Phone: c.Phone, Hours: c.Hours,
		FetchedAt: c.FetchedAt, Stale: stale,
	}
}
