package platform

import (
	"context"
	"encoding/json"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ticket"
)

// Printers lee las impresoras instaladas. Es información del sistema, no una
// promesa: si no se puede leer, devuelve lista vacía sin error para que el
// diálogo de resultado siga siendo usable.
func Printers() ([]ticket.Printer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	switch runtime.GOOS {
	case "windows":
		return windowsPrinters(ctx)
	default:
		return unixPrinters(ctx)
	}
}

func windowsPrinters(ctx context.Context) ([]ticket.Printer, error) {
	const script = `Get-CimInstance Win32_Printer |
Select-Object Name,Default,WorkOffline,Shared |
ConvertTo-Json -Compress`
	out, err := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive",
		"-WindowStyle", "Hidden", "-Command", script).Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return legacyWindowsPrinters(ctx)
	}

	var rows []struct {
		Name        string `json:"Name"`
		Default     bool   `json:"Default"`
		WorkOffline bool   `json:"WorkOffline"`
		Shared      bool   `json:"Shared"`
	}
	if err := json.Unmarshal(out, &rows); err != nil {
		var one struct {
			Name        string `json:"Name"`
			Default     bool   `json:"Default"`
			WorkOffline bool   `json:"WorkOffline"`
			Shared      bool   `json:"Shared"`
		}
		if err := json.Unmarshal(out, &one); err != nil {
			return legacyWindowsPrinters(ctx)
		}
		rows = append(rows, one)
	}

	list := make([]ticket.Printer, 0, len(rows))
	for _, r := range rows {
		name := strings.TrimSpace(r.Name)
		if name == "" {
			continue
		}
		list = append(list, ticket.Printer{
			Name: name, Default: r.Default, Shared: r.Shared, Offline: r.WorkOffline,
		})
	}
	return list, nil
}

// legacyWindowsPrinters cubre equipos donde Get-CimInstance no responde.
func legacyWindowsPrinters(ctx context.Context) ([]ticket.Printer, error) {
	out, err := exec.CommandContext(ctx, "wmic", "printer", "get", "name,default", "/format:csv").Output()
	if err != nil {
		return []ticket.Printer{}, nil
	}
	list := make([]ticket.Printer, 0, 4)
	for _, line := range strings.Split(string(out), "\n") {
		parts := strings.Split(strings.TrimSpace(line), ",")
		if len(parts) < 3 {
			continue
		}
		def := strings.EqualFold(strings.TrimSpace(parts[1]), "TRUE")
		name := strings.TrimSpace(parts[len(parts)-1])
		if name == "" || strings.EqualFold(name, "Name") {
			continue
		}
		list = append(list, ticket.Printer{Name: name, Default: def})
	}
	return list, nil
}

func unixPrinters(ctx context.Context) ([]ticket.Printer, error) {
	out, err := exec.CommandContext(ctx, "lpstat", "-p", "-d").Output()
	if err != nil {
		return []ticket.Printer{}, nil
	}
	defaultName := ""
	list := make([]ticket.Printer, 0, 4)
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "system default destination:"):
			defaultName = strings.TrimSpace(strings.TrimPrefix(line, "system default destination:"))
		case strings.HasPrefix(line, "printer "):
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				list = append(list, ticket.Printer{
					Name:    fields[1],
					Offline: strings.Contains(strings.ToLower(line), "disabled"),
				})
			}
		}
	}
	for i := range list {
		list[i].Default = list[i].Name == defaultName
	}
	return list, nil
}
