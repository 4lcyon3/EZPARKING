package bootstrap

import (
	"github.com/4lcyon3/ezparking/internal/app/billing"
	appblacklist "github.com/4lcyon3/ezparking/internal/app/blacklist"
	appconfig "github.com/4lcyon3/ezparking/internal/app/config"
	appdiagnostics "github.com/4lcyon3/ezparking/internal/app/diagnostics"
	appexpense "github.com/4lcyon3/ezparking/internal/app/expense"
	"github.com/4lcyon3/ezparking/internal/app/ingress"
	appmaintenance "github.com/4lcyon3/ezparking/internal/app/maintenance"
	appmanual "github.com/4lcyon3/ezparking/internal/app/manual"
	appmetrics "github.com/4lcyon3/ezparking/internal/app/metrics"
	appnotify "github.com/4lcyon3/ezparking/internal/app/notify"
	apponboarding "github.com/4lcyon3/ezparking/internal/app/onboarding"
	appoperator "github.com/4lcyon3/ezparking/internal/app/operator"
	appreport "github.com/4lcyon3/ezparking/internal/app/report"
	apptariff "github.com/4lcyon3/ezparking/internal/app/tariff"
	appticket "github.com/4lcyon3/ezparking/internal/app/ticket"
	appwithdrawal "github.com/4lcyon3/ezparking/internal/app/withdrawal"
	"github.com/4lcyon3/ezparking/internal/infra/backup"
	"github.com/4lcyon3/ezparking/internal/infra/export"
	"github.com/4lcyon3/ezparking/internal/infra/platform"
	"github.com/4lcyon3/ezparking/internal/infra/security"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
	"github.com/4lcyon3/ezparking/internal/infra/ticketpdf"
)

// Estos métodos son el único punto donde el dominio y la infraestructura se conocen.
func (r *Runtime) IngressDeps() ingress.Deps {
	return ingress.Deps{
		Stays:        sqlite.NewStayRepo(r.DB),
		Types:        sqlite.NewVehicleTypeRepo(r.DB),
		Tariffs:      sqlite.NewTariffRepo(r.DB),
		Installation: sqlite.NewInstallationRepo(r.DB),
		Audit:        sqlite.NewAuditWriter(r.DB),
		Tx:           sqlite.NewTxManager(r.DB),
		Clock:        platform.SystemClock{},
		Blacklist:    sqlite.NewBlacklistRepo(r.DB),
		Hours:        sqlite.NewHoursRepo(r.DB),
	}
}

func (r *Runtime) BillingDeps() billing.Deps {
	return billing.Deps{
		Stays:        sqlite.NewStayRepo(r.DB),
		Payments:     sqlite.NewPaymentRepo(r.DB),
		Penalties:    sqlite.NewPenaltyRepo(r.DB),
		Methods:      sqlite.NewPaymentMethodRepo(r.DB),
		Settings:     sqlite.NewSettingsRepo(r.DB),
		Installation: sqlite.NewInstallationRepo(r.DB),
		Audit:        sqlite.NewAuditWriter(r.DB),
		Tx:           sqlite.NewTxManager(r.DB),
		Clock:        platform.SystemClock{},
		Hasher:       security.PINHasher{},
	}
}

func (r *Runtime) WithdrawalDeps() appwithdrawal.Deps {
	return appwithdrawal.Deps{
		Stays:        sqlite.NewStayRepo(r.DB),
		Withdrawals:  sqlite.NewWithdrawalRepo(r.DB),
		Installation: sqlite.NewInstallationRepo(r.DB),
		Audit:        sqlite.NewAuditWriter(r.DB),
		Tx:           sqlite.NewTxManager(r.DB),
		Clock:        platform.SystemClock{},
	}
}
func (r *Runtime) BlacklistDeps() *appblacklist.Service {
	return appblacklist.New(
		sqlite.NewBlacklistRepo(r.DB),
		sqlite.NewAuditWriter(r.DB),
		platform.SystemClock{},
	)
}

func (r *Runtime) MetricsDeps() appmetrics.Deps {
	return appmetrics.Deps{
		Metrics:      sqlite.NewMetricsRepo(r.DB),
		Installation: sqlite.NewInstallationRepo(r.DB),
		Clock:        platform.SystemClock{},
	}
}

func (r *Runtime) ExpenseDeps() appexpense.Deps {
	return appexpense.Deps{
		Expenses:     sqlite.NewExpenseRepo(r.DB),
		Installation: sqlite.NewInstallationRepo(r.DB),
		Settings:     sqlite.NewSettingsRepo(r.DB),
		Hasher:       security.PINHasher{},
		Audit:        sqlite.NewAuditWriter(r.DB),
		Tx:           sqlite.NewTxManager(r.DB),
		Clock:        platform.SystemClock{},
	}
}

func (r *Runtime) ReportDeps() appreport.Deps {
	return appreport.Deps{
		Reports:      sqlite.NewReportRepo(r.DB),
		Installation: sqlite.NewInstallationRepo(r.DB),
		Renderer:     export.Renderer{},
		Sink:         platform.ExportSink{},
		Clock:        platform.SystemClock{},
	}
}

func (r *Runtime) TariffDeps() apptariff.Deps {
	return apptariff.Deps{
		Tariffs:      sqlite.NewTariffRepo(r.DB),
		Types:        sqlite.NewVehicleTypeRepo(r.DB),
		Installation: sqlite.NewInstallationRepo(r.DB),
		Audit:        sqlite.NewAuditWriter(r.DB),
		Tx:           sqlite.NewTxManager(r.DB),
		Clock:        platform.SystemClock{},
	}
}

func (r *Runtime) ConfigDeps() appconfig.Deps {
	return appconfig.Deps{
		Profile:      sqlite.NewProfileRepo(r.DB),
		Types:        sqlite.NewVehicleTypeAdminRepo(r.DB),
		Methods:      sqlite.NewPaymentMethodAdminRepo(r.DB),
		Penalties:    sqlite.NewPenaltyAdminRepo(r.DB),
		Categories:   sqlite.NewExpenseCategoryAdminRepo(r.DB),
		Hours:        sqlite.NewHoursRepo(r.DB),
		Notify:       sqlite.NewNotificationRepo(r.DB),
		Installation: sqlite.NewInstallationRepo(r.DB),
		Settings:     sqlite.NewSettingsRepo(r.DB),
		Hasher:       security.PINHasher{},
		Audit:        sqlite.NewAuditWriter(r.DB),
		Tx:           sqlite.NewTxManager(r.DB),
		Clock:        platform.SystemClock{},
		Lifecycle:    sqlite.NewCatalogLifecycleRepo(r.DB),
	}
}

func (r *Runtime) NotifyDeps() appnotify.Deps {
	dir, err := platform.SubDir("backups")
	if err != nil {
		dir = ""
	}
	deps := appnotify.Deps{
		Rules:  sqlite.NewNotificationRepo(r.DB),
		Feed:   sqlite.NewAlertFeed(r.DB),
		Backup: backup.State{Dir: dir},
		Clock:  platform.SystemClock{},
	}
	if mgr, err := backup.NewManager(r.DB); err == nil {
		deps.Restore = mgr
	}
	return deps
}

func (r *Runtime) MaintenanceDeps() (appmaintenance.Deps, error) {
	m, err := backup.NewManager(r.DB)
	if err != nil {
		return appmaintenance.Deps{}, err
	}
	return appmaintenance.Deps{
		Backups:  m,
		Settings: sqlite.NewSettingsRepo(r.DB),
		Hasher:   security.PINHasher{},
		Audit:    sqlite.NewAuditWriter(r.DB),
		Clock:    platform.SystemClock{},
		Repo:     sqlite.NewMaintenanceRepo(r.DB),
	}, nil
}

func (r *Runtime) DiagnosticsDeps(version, vendor string) appdiagnostics.Deps {
	appdiagnostics.SetDirectorySource(platform.SupportDirectory{
		URL: appdiagnostics.SupportDirectoryURL,
	})
	return appdiagnostics.Deps{
		Logs:         r.Logs,
		Support:      platform.SupportStore{},
		Installation: sqlite.NewInstallationRepo(r.DB),
		Audit:        sqlite.NewAuditWriter(r.DB),
		Clock:        platform.SystemClock{},
		Version:      version,
		Vendor:       vendor,
	}
}

func (r *Runtime) OnboardingDeps() apponboarding.Deps {
	return apponboarding.Deps{
		Installation: sqlite.NewInstallationRepo(r.DB),
		Onboarding:   sqlite.NewOnboardingRepo(r.DB),
		Profile:      sqlite.NewProfileRepo(r.DB),
		Tariffs:      sqlite.NewTariffRepo(r.DB),
		Types:        sqlite.NewVehicleTypeRepo(r.DB),
		Hours:        sqlite.NewHoursRepo(r.DB),
		Settings:     sqlite.NewSettingsRepo(r.DB),
		Hasher:       security.PINHasher{},
		Audit:        sqlite.NewAuditWriter(r.DB),
		Tx:           sqlite.NewTxManager(r.DB),
		Clock:        platform.SystemClock{},
	}
}

func (r *Runtime) OperatorDeps() appoperator.Deps {
	return appoperator.Deps{
		Repo:  sqlite.NewOperatorRepo(r.DB),
		Audit: sqlite.NewAuditWriter(r.DB),
		Clock: platform.SystemClock{},
	}
}

func (r *Runtime) ManualDeps(version, vendor string) appmanual.Deps {
	return appmanual.Deps{
		Sink:    platform.ExportSink{},
		Audit:   sqlite.NewAuditWriter(r.DB),
		Clock:   platform.SystemClock{},
		Version: version,
		Vendor:  vendor,
	}
}

func (r *Runtime) TicketDeps() appticket.Deps {
	return appticket.Deps{
		Stays:        sqlite.NewStayRepo(r.DB),
		Types:        sqlite.NewVehicleTypeRepo(r.DB),
		Payments:     sqlite.NewPaymentRepo(r.DB),
		Methods:      sqlite.NewPaymentMethodRepo(r.DB),
		Installation: sqlite.NewInstallationRepo(r.DB),
		Profile:      sqlite.NewProfileRepo(r.DB),
		Prints:       sqlite.NewTicketRepo(r.DB),
		Renderer:     ticketpdf.Renderer{},
		Spool:        platform.TicketSpool{},
		Printers:     platform.Printers,
		Audit:        sqlite.NewAuditWriter(r.DB),
		Tx:           sqlite.NewTxManager(r.DB),
		Clock:        platform.SystemClock{},
	}
}
