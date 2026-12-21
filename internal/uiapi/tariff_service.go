package uiapi

import (
	"context"
	"time"

	apptariff "github.com/4lcyon3/ezparking/internal/app/tariff"
	dtariff "github.com/4lcyon3/ezparking/internal/domain/tariff"
)

type TariffService struct{ svc *apptariff.Service }

func NewTariffService(s *apptariff.Service) *TariffService { return &TariffService{svc: s} }

type TierDTO struct {
	Order           int    `json:"order"`
	Kind            string `json:"kind"`
	LimitMode       string `json:"limitMode"`
	LimitMinutes    int    `json:"limitMinutes"`
	LimitClockLocal string `json:"limitClockLocal"`
	ForceNextDay    bool   `json:"forceNextDay"`
	Repeat          bool   `json:"repeat"`
	UnitMinutes     int    `json:"unitMinutes"`
	PriceMinor      int64  `json:"priceMinor"`
	Fraction        string `json:"fraction"`
}

type DraftDTO struct {
	SchemeID       int64     `json:"schemeId"`
	Name           string    `json:"name"`
	VehicleTypeID  int64     `json:"vehicleTypeId"`
	Unit           string    `json:"unit"`
	AllowsQuantity bool      `json:"allowsQuantity"`
	Tiers          []TierDTO `json:"tiers"`
	Operator       string    `json:"operator"`
}

type SchemeViewDTO struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	VehicleTypeID  int64     `json:"vehicleTypeId"`
	Unit           string    `json:"unit"`
	AllowsQuantity bool      `json:"allowsQuantity"`
	Active         bool      `json:"active"`
	VersionID      int64     `json:"versionId"`
	VersionNum     int       `json:"versionNum"`
	Tiers          []TierDTO `json:"tiers"`
	Archived       bool      `json:"archived"`
}

type SaveResultDTO struct {
	SchemeID   int64 `json:"schemeId"`
	VersionID  int64 `json:"versionId"`
	VersionNum int   `json:"versionNum"`
	NewVersion bool  `json:"newVersion"`
}

type PreviewRequest struct {
	Tiers       []TierDTO `json:"tiers"`
	StayMinutes int       `json:"stayMinutes"`
	Quantity    int       `json:"quantity"`
}

type PreviewSegmentDTO struct {
	Order       int    `json:"order"`
	Note        string `json:"note"`
	Units       int    `json:"units"`
	AmountMinor int64  `json:"amountMinor"`
}

type PreviewResultDTO struct {
	TotalMinor int64               `json:"totalMinor"`
	Currency   string              `json:"currency"`
	Digits     int                 `json:"digits"`
	Segments   []PreviewSegmentDTO `json:"segments"`
	HasCover   bool                `json:"hasCover"`
	CoverUntil string              `json:"coverUntil"`
}

func toTierDTO(t dtariff.Tier) TierDTO {
	return TierDTO{
		Order: t.Order, Kind: string(t.Kind), LimitMode: string(t.LimitMode),
		LimitMinutes: t.LimitMinutes, LimitClockLocal: t.LimitClockLocal,
		ForceNextDay: t.ForceNextDay, Repeat: t.Repeat,
		UnitMinutes: t.UnitMinutes, PriceMinor: t.PriceMinor, Fraction: string(t.Fraction),
	}
}

func toTier(d TierDTO, order int) dtariff.Tier {
	fraction := dtariff.FractionPolicy(d.Fraction)
	if fraction == "" {
		fraction = dtariff.FractionStarted
	}
	return dtariff.Tier{
		Order: order, Kind: dtariff.TierKind(d.Kind), LimitMode: dtariff.LimitMode(d.LimitMode),
		LimitMinutes: d.LimitMinutes, LimitClockLocal: d.LimitClockLocal,
		ForceNextDay: d.ForceNextDay, Repeat: d.Repeat,
		UnitMinutes: d.UnitMinutes, PriceMinor: d.PriceMinor, Fraction: fraction,
	}
}

func (s *TariffService) List() ([]SchemeViewDTO, error) {
	views, err := s.svc.List(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]SchemeViewDTO, 0, len(views))
	for _, v := range views {
		out = append(out, toSchemeViewDTO(v))
	}
	return out, nil
}

func (s *TariffService) Get(schemeID int64) (SchemeViewDTO, error) {
	v, err := s.svc.Get(context.Background(), schemeID)
	if err != nil {
		return SchemeViewDTO{}, err
	}
	return toSchemeViewDTO(v), nil
}

func toSchemeViewDTO(v apptariff.SchemeView) SchemeViewDTO {
	out := SchemeViewDTO{
		ID: v.Scheme.ID, Name: v.Scheme.Name, VehicleTypeID: v.Scheme.VehicleTypeID,
		Unit: string(v.Scheme.Unit), AllowsQuantity: v.Scheme.AllowsQuantity, Active: v.Scheme.Active,
		Tiers:    make([]TierDTO, 0),
		Archived: v.Scheme.Archived,
	}
	if v.Version != nil {
		out.VersionID, out.VersionNum = v.Version.ID, v.Version.Version
		for _, t := range v.Version.Tiers {
			out.Tiers = append(out.Tiers, toTierDTO(t))
		}
	}
	return out
}

func (s *TariffService) Save(d DraftDTO) (SaveResultDTO, error) {
	tiers := make([]dtariff.Tier, 0, len(d.Tiers))
	for i, t := range d.Tiers {
		tiers = append(tiers, toTier(t, i+1))
	}
	res, err := s.svc.Save(context.Background(), dtariff.Draft{
		SchemeID: d.SchemeID, Name: d.Name, VehicleTypeID: d.VehicleTypeID,
		Unit: dtariff.SchemeUnit(d.Unit), AllowsQuantity: d.AllowsQuantity, Tiers: tiers,
	}, d.Operator)
	if err != nil {
		return SaveResultDTO{}, err
	}
	return SaveResultDTO{
		SchemeID: res.SchemeID, VersionID: res.VersionID,
		VersionNum: res.VersionNum, NewVersion: res.NewVersion,
	}, nil
}

func (s *TariffService) SetActive(schemeID int64, active bool, operator string) error {
	return s.svc.SetActive(context.Background(), schemeID, active, operator)
}

func (s *TariffService) Preview(r PreviewRequest) (PreviewResultDTO, error) {
	tiers := make([]dtariff.Tier, 0, len(r.Tiers))
	for i, t := range r.Tiers {
		tiers = append(tiers, toTier(t, i+1))
	}
	res, err := s.svc.Preview(context.Background(), apptariff.PreviewInput{
		Tiers: tiers, StayMinutes: r.StayMinutes, Quantity: r.Quantity,
	})
	if err != nil {
		return PreviewResultDTO{}, err
	}
	out := PreviewResultDTO{
		TotalMinor: res.TotalMinor, Currency: res.Currency, Digits: res.Digits,
		Segments: make([]PreviewSegmentDTO, 0, len(res.Segments)), HasCover: res.HasCover,
	}
	if res.HasCover {
		out.CoverUntil = res.CoverUntil.UTC().Format(time.RFC3339)
	}
	for _, sg := range res.Segments {
		out.Segments = append(out.Segments, PreviewSegmentDTO{
			Order: sg.Order, Note: sg.Note, Units: sg.Units, AmountMinor: sg.AmountMinor,
		})
	}
	return out, nil
}

type DeleteInfoDTO struct {
	Active         bool `json:"active"`
	UsageCount     int  `json:"usageCount"`
	InsideCount    int  `json:"insideCount"`
	MustDeactivate bool `json:"mustDeactivate"`
	Blocked        bool `json:"blocked"`
	WillDelete     bool `json:"willDelete"`
	WillArchive    bool `json:"willArchive"`
}

func toDeleteInfoDTO(i apptariff.DeleteInfo) DeleteInfoDTO {
	return DeleteInfoDTO{
		Active: i.Active, UsageCount: i.UsageCount, InsideCount: i.InsideCount,
		MustDeactivate: i.MustDeactivate, Blocked: i.Blocked,
		WillDelete: i.WillDelete, WillArchive: i.WillArchive,
	}
}

func (s *TariffService) DeleteInfo(schemeID int64) (DeleteInfoDTO, error) {
	i, err := s.svc.DeleteInfo(context.Background(), schemeID)
	if err != nil {
		return DeleteInfoDTO{}, err
	}
	return toDeleteInfoDTO(i), nil
}

func (s *TariffService) Delete(schemeID int64, operator string) (DeleteInfoDTO, error) {
	i, err := s.svc.Delete(context.Background(), schemeID, operator)
	if err != nil {
		return DeleteInfoDTO{}, err
	}
	return toDeleteInfoDTO(i), nil
}

func (s *TariffService) Restore(schemeID int64, operator string) error {
	return s.svc.Restore(context.Background(), schemeID, operator)
}
