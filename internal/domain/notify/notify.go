// Package notify define el catálogo de eventos notificables y las reglas que
// el administrador activa. El catálogo vive aquí, en el dominio: añadir un
// caso nuevo es añadir una entrada, no cambiar la persistencia ni la UI.
package notify

// Event describe algo que el sistema puede detectar. RequiresThreshold indica
// que la regla necesita un umbral en minutos para tener sentido.
type Event struct {
	Code              string
	Label             string
	Description       string
	RequiresThreshold bool
	DefaultThreshold  int
}

// Events son los casos que el sistema YA sabe detectar sin lógica nueva.
// Los casos adicionales que definas después se agregan a esta lista.
var Events = []Event{
	{
		Code: "PERIODO_VENCIDO", Label: "Periodo contratado vencido",
		Description: "El vehículo superó la cobertura que contrató al ingresar.",
	},
	{
		Code: "FUERA_HORARIO", Label: "Ingreso fuera de horario",
		Description: "Se registró un ingreso fuera del horario del establecimiento.",
	},
	{
		Code: "LISTA_NEGRA", Label: "Placa en lista negra",
		Description: "Se intentó ingresar una placa restringida; muestra el motivo registrado.",
	},
	{
		Code: "FUGA", Label: "Fuga registrada",
		Description: "Un vehículo salió sin pagar y se registró el retiro por fuga.",
	},
	{
		Code: "PERMANENCIA_PROLONGADA", Label: "Permanencia prolongada",
		Description:       "Un vehículo lleva dentro más tiempo del umbral indicado.",
		RequiresThreshold: true, DefaultThreshold: 720,
	},
	{
		Code: "RESPALDO_FALLIDO", Label: "Respaldo fallido",
		Description: "La copia de seguridad programada no pudo completarse.",
	},
	{
		// Ocurre durante el arranque, antes de que exista interfaz. Sin este
		// evento, un fallo al restaurar solo se vería abriendo Respaldos.
		Code: "RESTAURACION", Label: "Resultado de restauración",
		Description: "Informa si la copia restaurada se aplicó al reiniciar, o por qué falló.",
	},
}

func EventByCode(code string) (Event, bool) {
	for _, e := range Events {
		if e.Code == code {
			return e, true
		}
	}
	return Event{}, false
}

// Rule es la decisión persistida del administrador sobre un evento.
type Rule struct {
	Event            Event
	Active           bool
	ThresholdMinutes int
}
