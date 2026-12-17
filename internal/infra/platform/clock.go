package platform

import "time"

// SystemClock es el reloj real del sistema. El motor de tarifas nunca lo llama
// directamente: recibe la hora desde el caso de uso, para que toda una operación
// use UNA sola referencia temporal (§3.4). En las pruebas se sustituye por un
// reloj fijo, y por eso el dominio depende de la interfaz ports.Clock y no de esto.
type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now() }
