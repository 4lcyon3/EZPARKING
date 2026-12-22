package uiapi

import (
	"context"

	appconfig "github.com/4lcyon3/ezparking/internal/app/config"
	"github.com/4lcyon3/ezparking/internal/domain/catalog"
	"github.com/4lcyon3/ezparking/internal/domain/hours"
	"github.com/4lcyon3/ezparking/internal/domain/installation"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/settings"
)

type ConfigService struct{ svc *appconfig.Service }

func NewConfigService(s *appconfig.Service) *ConfigService { return &ConfigService{svc: s} }

type BusinessDTO struct {
	Name     string `json:"name"`
	Document string `json:"document"`
	Address  string `json:"address"`
	Phone    string `json:"phone"`
	Country  string `json:"country"`
	Language string `json:"language"`
	Timezone string `json:"timezone"`
	Operator string `json:"operator"`
}

type ConfigOverviewDTO struct {
	Business       BusinessDTO `json:"business"`
	Currency       string      `json:"currency"`
	MinorDigits    int         `json:"minorDigits"`
	CurrencyLocked bool        `json:"currencyLocked"`
	ExitMode       string      `json:"exitMode"`
	PINConfigured  bool        `json:"pinConfigured"`
	VehicleIcons   []string    `json:"vehicleIcons"`
	MethodIcons    []string    `json:"methodIcons"`
	WeekdayNames   []string    `json:"weekdayNames"`
}

type VehicleTypeDTO struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	IconKey       string `json:"iconKey"`
	RequiresPlate bool   `json:"requiresPlate"`
	Active        bool   `json:"active"`
	Operator      string `json:"operator"`
}

type MethodDTO struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	IconKey  string `json:"iconKey"`
	Active   bool   `json:"active"`
	Operator string `json:"operator"`
}

type PenaltyDTO struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	AmountMinor int64  `json:"amountMinor"`
	Active      bool   `json:"active"`
	Operator    string `json:"operator"`
}

type CategoryDTO struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Active   bool   `json:"active"`
	Operator string `json:"operator"`
}

type HoursDayDTO struct {
	Weekday    int    `json:"weekday"`
	OpenLocal  string `json:"openLocal"`
	CloseLocal string `json:"closeLocal"`
	Closed     bool   `json:"closed"`
	AlwaysOpen bool   `json:"alwaysOpen"`
}

type NotificationRuleDTO struct {
	Code              string `json:"code"`
	Label             string `json:"label"`
	Description       string `json:"description"`
	RequiresThreshold bool   `json:"requiresThreshold"`
	Active            bool   `json:"active"`
	ThresholdMinutes  int    `json:"thresholdMinutes"`
}

func (s *ConfigService) Overview() (ConfigOverviewDTO, error) {
	ov, err := s.svc.Overview(context.Background())
	if err != nil {
		return ConfigOverviewDTO{}, err
	}
	return ConfigOverviewDTO{
		Business: BusinessDTO{
			Name: ov.Business.Name, Document: ov.Business.Document, Address: ov.Business.Address,
			Phone: ov.Business.Phone, Country: ov.Business.Country,
			Language: ov.Business.Language, Timezone: ov.Business.Timezone,
		},
		Currency: ov.Currency, MinorDigits: ov.MinorDigits, CurrencyLocked: ov.CurrencyLocked,
		ExitMode: string(ov.ExitMode), PINConfigured: ov.PINConfigured,
		VehicleIcons: ov.VehicleIcons, MethodIcons: ov.MethodIcons, WeekdayNames: ov.WeekdayNames,
	}, nil
}

func (s *ConfigService) SaveBusiness(r BusinessDTO) error {
	return s.svc.SaveBusiness(context.Background(), installation.Business{
		Name: r.Name, Document: r.Document, Address: r.Address, Phone: r.Phone,
		Country: r.Country, Language: r.Language, Timezone: r.Timezone,
	}, r.Operator)
}

func (s *ConfigService) SetExitMode(mode, operator string) error {
	return s.svc.SetExitMode(context.Background(), settings.ExitMode(mode), operator)
}

func (s *ConfigService) SetPIN(pin, operator string) error {
	return s.svc.SetPIN(context.Background(), pin, operator)
}

func (s *ConfigService) VehicleTypes() ([]VehicleTypeDTO, error) {
	rows, err := s.svc.VehicleTypes(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]VehicleTypeDTO, 0, len(rows))
	for _, v := range rows {
		out = append(out, VehicleTypeDTO{
			ID: v.ID, Name: v.Name, IconKey: v.IconKey, RequiresPlate: v.RequiresPlate, Active: v.Active,
		})
	}
	return out, nil
}

func (s *ConfigService) SaveVehicleType(r VehicleTypeDTO) error {
	return s.svc.SaveVehicleType(context.Background(), catalog.VehicleType{
		ID: r.ID, Name: r.Name, IconKey: r.IconKey, RequiresPlate: r.RequiresPlate, Active: r.Active,
	}, r.Operator)
}

func (s *ConfigService) SetVehicleTypeActive(id int64, active bool, operator string) error {
	return s.svc.SetVehicleTypeActive(context.Background(), id, active, operator)
}

func (s *ConfigService) PaymentMethods() ([]MethodDTO, error) {
	rows, err := s.svc.PaymentMethods(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]MethodDTO, 0, len(rows))
	for _, m := range rows {
		out = append(out, MethodDTO{ID: m.ID, Name: m.Name, IconKey: m.IconKey, Active: m.Active})
	}
	return out, nil
}

func (s *ConfigService) SavePaymentMethod(r MethodDTO) error {
	return s.svc.SavePaymentMethod(context.Background(), catalog.Method{
		ID: r.ID, Name: r.Name, IconKey: r.IconKey, Active: r.Active,
	}, r.Operator)
}

func (s *ConfigService) SetPaymentMethodActive(id int64, active bool, operator string) error {
	return s.svc.SetPaymentMethodActive(context.Background(), id, active, operator)
}

func (s *ConfigService) Penalties() ([]PenaltyDTO, error) {
	rows, err := s.svc.Penalties(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]PenaltyDTO, 0, len(rows))
	for _, p := range rows {
		out = append(out, PenaltyDTO{
			ID: p.ID, Name: p.Name, Description: p.Description,
			AmountMinor: int64(p.AmountMinor), Active: p.Active,
		})
	}
	return out, nil
}

func (s *ConfigService) SavePenalty(r PenaltyDTO) error {
	return s.svc.SavePenalty(context.Background(), catalog.Penalty{
		ID: r.ID, Name: r.Name, Description: r.Description,
		AmountMinor: money.Amount(r.AmountMinor), Active: r.Active,
	}, r.Operator)
}

func (s *ConfigService) SetPenaltyActive(id int64, active bool, operator string) error {
	return s.svc.SetPenaltyActive(context.Background(), id, active, operator)
}

func (s *ConfigService) ExpenseCategories() ([]CategoryDTO, error) {
	rows, err := s.svc.ExpenseCategories(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]CategoryDTO, 0, len(rows))
	for _, c := range rows {
		out = append(out, CategoryDTO{ID: c.ID, Name: c.Name, Active: c.Active})
	}
	return out, nil
}

func (s *ConfigService) SaveExpenseCategory(r CategoryDTO) error {
	return s.svc.SaveExpenseCategory(context.Background(), catalog.Category{
		ID: r.ID, Name: r.Name, Active: r.Active,
	}, r.Operator)
}

func (s *ConfigService) SetExpenseCategoryActive(id int64, active bool, operator string) error {
	return s.svc.SetExpenseCategoryActive(context.Background(), id, active, operator)
}

func (s *ConfigService) Hours() ([]HoursDayDTO, error) {
	rows, err := s.svc.Hours(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]HoursDayDTO, 0, len(rows))
	for _, d := range rows {
		out = append(out, HoursDayDTO{
			Weekday: d.Weekday, OpenLocal: d.OpenLocal, CloseLocal: d.CloseLocal,
			Closed: d.Closed, AlwaysOpen: d.AlwaysOpen,
		})
	}
	return out, nil
}

func (s *ConfigService) SaveHours(days []HoursDayDTO, operator string) error {
	in := make([]hours.Day, 0, len(days))
	for _, d := range days {
		in = append(in, hours.Day{
			Weekday: d.Weekday, OpenLocal: d.OpenLocal, CloseLocal: d.CloseLocal,
			Closed: d.Closed, AlwaysOpen: d.AlwaysOpen,
		})
	}
	return s.svc.SaveHours(context.Background(), in, operator)
}

func (s *ConfigService) Notifications() ([]NotificationRuleDTO, error) {
	rows, err := s.svc.Notifications(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]NotificationRuleDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, NotificationRuleDTO{
			Code: r.Event.Code, Label: r.Event.Label, Description: r.Event.Description,
			RequiresThreshold: r.Event.RequiresThreshold,
			Active:            r.Active, ThresholdMinutes: r.ThresholdMinutes,
		})
	}
	return out, nil
}

func (s *ConfigService) SetNotification(code string, active bool, threshold int, operator string) error {
	return s.svc.SetNotification(context.Background(), code, active, threshold, operator)
}
