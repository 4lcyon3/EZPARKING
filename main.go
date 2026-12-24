package main

import (
	"context"
	"embed"
	"log"
	"log/slog"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/billing"
	appconfig "github.com/4lcyon3/ezparking/internal/app/config"
	appexpense "github.com/4lcyon3/ezparking/internal/app/expense"
	"github.com/4lcyon3/ezparking/internal/app/ingress"
	appmetrics "github.com/4lcyon3/ezparking/internal/app/metrics"
	appnotify "github.com/4lcyon3/ezparking/internal/app/notify"
	appreport "github.com/4lcyon3/ezparking/internal/app/report"
	apptariff "github.com/4lcyon3/ezparking/internal/app/tariff"
	appwithdrawal "github.com/4lcyon3/ezparking/internal/app/withdrawal"
	"github.com/4lcyon3/ezparking/internal/infra/bootstrap"
	"github.com/4lcyon3/ezparking/internal/uiapi"
	"github.com/wailsapp/wails/v3/pkg/application"

	_ "time/tzdata"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	appVersion = "0.1.0"
	appID      = "com.genesys.ezparking"
)

func main() {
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

	app := application.New(application.Options{
		Name:        "ezparking",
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
		},
		MarshalError: uiapi.MarshalError,
		Assets:       application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Flags:        map[string]any{"appVersion": appVersion, "vendor": "Genesys"},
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
		Title:            "ezparking",
		Width:            1280,
		Height:           800,
		MinWidth:         1024,
		MinHeight:        640,
		InitialPosition:  application.WindowCentered,
		BackgroundColour: application.NewRGB(248, 250, 252),
		Hidden:           true, // la muestra UIService.Ready()
		URL:              "/",
	})
	winRef.Set(win)

	go func() {
		time.Sleep(5 * time.Second)
		if w := winRef.Get(); w != nil && !w.IsVisible() {
			w.Show()
		}
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
