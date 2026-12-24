package ports

import "time"

// SupportPackage es un reporte ya descargado, listo para enviar por correo.
type SupportPackage struct {
	Name      string
	Path      string
	SizeBytes int64
	CreatedAt time.Time
}

// SupportContact son los datos de contacto que publica la página de soporte.
// Nunca se compilan dentro de la aplicación: se leen de la página y se cachean
// en la carpeta de datos del equipo.
type SupportContact struct {
	Email     string
	Phone     string
	Hours     string
	FetchedAt time.Time
	Stale     bool
}

// SupportStore guarda los reportes en su propia carpeta, distinta de las
// exportaciones financieras y del registro técnico.
type SupportStore interface {
	Dir() string
	Save(name string, data []byte) (string, error)
	List() ([]SupportPackage, error)
	Remove(name string) error
	Open(path string) error
	OpenDir() error
	// OpenURL abre la página de soporte en el navegador del sistema.
	OpenURL(url string) error
}
