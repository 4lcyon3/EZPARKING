package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/billing"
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
	"github.com/4lcyon3/ezparking/internal/infra/bootstrap"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
	"github.com/4lcyon3/ezparking/internal/uiapi"
	"github.com/wailsapp/wails/v3/pkg/application"

	_ "time/tzdata"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	appVersion = "1.0.0-beta"
	appID      = "com.genesys.ezparking"
	appCorp    = "Genesys"
)

func main() {
	if res, err := backup.ApplyPending(); err != nil {
		fmt.Fprintln(os.Stderr, "restauración pendiente no aplicada:", err)
	} else if res.Applied {
		fmt.Println("Restauración aplicada desde", res.Source, "· estado previo guardado en", res.SafetyCopy)
	}

	rt, err := bootstrap.Start(context.Background())
	if err != nil {
		log.Fatalf("arranque: %v", err)
	}
	winRef := &uiapi.WindowRef{}

	bringToFront := func() {
		w := winRef.Get()
		if w == nil {
			return
		}
		if w.IsMinimised() {
			w.UnMinimise()
		}
		w.Show()
		w.Focus()
	}

	ingressSvc := ingress.New(rt.IngressDeps())
	billingSvc := billing.New(rt.BillingDeps())
	withdrawalSvc := appwithdrawal.New(rt.WithdrawalDeps())
	blacklistSvc := rt.BlacklistDeps()
	dashboardSvc := appmetrics.New(rt.MetricsDeps())
	expenseSvc := appexpense.New(rt.ExpenseDeps())
	reportSvc := appreport.New(rt.ReportDeps())
	tariffSvc := apptariff.New(rt.TariffDeps())
	configSvc := appconfig.New(rt.ConfigDeps())
	notifySvc := appnotify.New(rt.NotifyDeps())
	ticketSvc := appticket.New(rt.TicketDeps())
	maintenanceDeps, err := rt.MaintenanceDeps()
	if err != nil {
		panic(err)
	}
	maintenanceSvc := appmaintenance.New(maintenanceDeps)
	maintenanceAuto := appmaintenance.NewAuto(maintenanceSvc, sqlite.NewMaintenanceRepo(rt.DB))
	maintenanceAuto.Start()
	rt.ExitBackup = func(_ context.Context) {
		if r := maintenanceAuto.Stop(); r.Error != "" {
			fmt.Fprintln(os.Stderr, "respaldo de cierre falló:", r.Error)
		} else if r.Created {
			fmt.Println("Respaldo de cierre creado:", r.Name)
		}
	}
	defer maintenanceAuto.Stop()

	diagnosticsSvc := appdiagnostics.New(rt.DiagnosticsDeps(appVersion, appCorp))
	uiapi.SetErrorSink(rt.Logs)
	uiapi.LogBoot(rt.Logs, appVersion, appCorp)
	defer rt.Logs.Close()

	onboardingSvc := apponboarding.New(rt.OnboardingDeps())
	operatorSvc := appoperator.New(rt.OperatorDeps())
	uiapi.SetOperatorSource(func() string {
		n, err := operatorSvc.Name(context.Background())
		if err != nil {
			return ""
		}
		return n
	})
	manualSvc := appmanual.New(rt.ManualDeps(appVersion, appCorp))

	app := application.New(application.Options{
		Name:        "EZPARKING",
		Description: "Gestión integral de estacionamientos · Genesys",
		Services: []application.Service{
			application.NewService(uiapi.NewAppInfoService(appVersion)),
			application.NewService(uiapi.NewUIService(winRef)),
			application.NewService(uiapi.NewVehicleService(ingressSvc)),
			application.NewService(uiapi.NewBillingService(billingSvc)),
			application.NewService(uiapi.NewWithdrawalService(withdrawalSvc)),
			application.NewService(uiapi.NewBlacklistService(blacklistSvc)),
			application.NewService(uiapi.NewDashboardService(dashboardSvc)),
			application.NewService(uiapi.NewExpenseService(expenseSvc)),
			application.NewService(uiapi.NewReportService(reportSvc)),
			application.NewService(uiapi.NewTariffService(tariffSvc)),
			application.NewService(uiapi.NewConfigService(configSvc)),
			application.NewService(uiapi.NewNotifyService(notifySvc)),
			application.NewService(uiapi.NewTicketService(ticketSvc)),
			application.NewService(uiapi.NewMaintenanceService(maintenanceSvc, maintenanceAuto)),
			application.NewService(uiapi.NewDiagnosticsService(diagnosticsSvc)),
			application.NewService(uiapi.NewOnboardingService(onboardingSvc)),
			application.NewService(uiapi.NewOperatorService(operatorSvc)),
			application.NewService(uiapi.NewManualService(manualSvc)),
		},
		MarshalError: uiapi.MarshalError,
		Assets:       application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Flags:        map[string]any{"appVersion": appVersion, "vendor": appCorp},
		Logger:       rt.Logger,
		LogLevel:     slog.LevelWarn,
		OnShutdown:   rt.Shutdown,
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               appID,
			OnSecondInstanceLaunch: func(_ application.SecondInstanceData) { bringToFront() },
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "EZPARKING",
		Width:            1280,
		Height:           800,
		MinWidth:         1024,
		MinHeight:        640,
		InitialPosition:  application.WindowCentered,
		BackgroundColour: application.NewRGB(248, 250, 252),
		Hidden:           true,
		URL:              "/",
	})
	winRef.Set(win)

	go func() {
		time.Sleep(12 * time.Second)
		w := winRef.Get()
		if w != nil && !w.IsVisible() {
			rt.Logger.Warn("la interfaz no avisó que estaba lista; mostrando la ventana")
			w.Show()
			w.Focus()
		}
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
