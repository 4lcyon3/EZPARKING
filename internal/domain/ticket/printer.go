package ticket

import "strings"

type Printer struct {
	Name    string
	Default bool
	Shared  bool
	Offline bool
}

func DefaultPrinter(list []Printer) Printer {
	for _, p := range list {
		if p.Default {
			return p
		}
	}
	if len(list) > 0 {
		return list[0]
	}
	return Printer{}
}

func ResolvePrinter(list []Printer, name string) Printer {
	name = strings.TrimSpace(name)
	if name != "" {
		for _, p := range list {
			if strings.EqualFold(p.Name, name) {
				return p
			}
		}
	}
	return DefaultPrinter(list)
}
