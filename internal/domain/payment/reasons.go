package payment

// ReversalReasons es el catálogo de motivos de anulación. No tiene valor por
// defecto a propósito: elegir el motivo debe ser una decisión consciente del
// operador, porque es el dato que da sentido a la auditoría.
var ReversalReasons = []string{
	"Placa equivocada",
	"Monto incorrecto",
	"Método de pago equivocado",
	"Otro",
}
