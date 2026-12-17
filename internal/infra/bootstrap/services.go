package bootstrap

import (
	"github.com/4lcyon3/ezparking/internal/app/ingress"
	"github.com/4lcyon3/ezparking/internal/infra/platform"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

// IngressDeps conecta los puertos del dominio con sus implementaciones reales.
// Este es el único sitio donde dominio e infraestructura se conocen.
func (r *Runtime) IngressDeps() ingress.Deps {
	return ingress.Deps{
		Stays:        sqlite.NewStayRepo(r.DB),
		Types:        sqlite.NewVehicleTypeRepo(r.DB),
		Tariffs:      sqlite.NewTariffRepo(r.DB),
		Installation: sqlite.NewInstallationRepo(r.DB),
		Audit:        sqlite.NewAuditWriter(r.DB),
		Tx:           sqlite.NewTxManager(r.DB),
		Clock:        platform.SystemClock{},
	}
}
