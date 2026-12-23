package config

import (
	"context"

	"github.com/4lcyon3/ezparking/internal/domain"
)

// PINConfigured indica si el establecimiento tiene PIN de administrador.
// La interfaz lo usa para decidir si debe pedir PIN antes de abrir Configuración.
func (s *Service) PINConfigured(ctx context.Context) (bool, error) {
	h, err := s.d.Settings.AdminPINHash(ctx)
	if err != nil {
		return false, err
	}
	return h != "", nil
}

// VerifyPIN comprueba el PIN contra el hash guardado. Sin PIN configurado no
// hay nada que verificar y se permite el paso; con PIN, solo el correcto abre.
func (s *Service) VerifyPIN(ctx context.Context, pin string) error {
	h, err := s.d.Settings.AdminPINHash(ctx)
	if err != nil {
		return err
	}
	if h == "" {
		return nil
	}
	if !s.d.Hasher.Verify(h, pin) {
		return domain.ErrInvalidPIN
	}
	return nil
}
