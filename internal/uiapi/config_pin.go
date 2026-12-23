package uiapi

import "context"

// PINConfigured permite a la interfaz decidir si debe pedir PIN antes de
// abrir Configuración. Sin PIN configurado, la entrada es libre.
func (s *ConfigService) PINConfigured() (bool, error) {
	return s.svc.PINConfigured(context.Background())
}

// VerifyPIN comprueba el PIN introducido en el diálogo de desbloqueo.
// Devuelve INVALID_PIN si no coincide; sin PIN configurado no hay nada que verificar.
func (s *ConfigService) VerifyPIN(pin string) error {
	return s.svc.VerifyPIN(context.Background(), pin)
}
