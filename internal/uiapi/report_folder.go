package uiapi

import "github.com/4lcyon3/ezparking/internal/infra/platform"

// OpenExportFolder abre la carpeta de reportes en el explorador del sistema.
func (s *ReportService) OpenExportFolder() error {
	return platform.ExportSink{}.OpenDir()
}

// ExportFolder devuelve la ruta de destino para mostrarla en pantalla.
func (s *ReportService) ExportFolder() (string, error) {
	return platform.ExportsDir()
}
