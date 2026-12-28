package manual

type BlockKind string

const (
	Para   BlockKind = "para"
	Steps  BlockKind = "steps"
	Bullet BlockKind = "bullet"
	Note   BlockKind = "note"
	Table  BlockKind = "table"
	Sub    BlockKind = "sub"
)

type Block struct {
	Kind  BlockKind
	Text  string
	Items []string
	Rows [][2]string
	Head [2]string
}

type Chapter struct {
	Title  string
	Intro  string
	Blocks []Block
}

func p(text string) Block       { return Block{Kind: Para, Text: text} }
func sub(t string) Block        { return Block{Kind: Sub, Text: t} }
func note(t string) Block       { return Block{Kind: Note, Text: t} }
func steps(i ...string) Block   { return Block{Kind: Steps, Items: i} }
func bullets(i ...string) Block { return Block{Kind: Bullet, Items: i} }
func table(head [2]string, rows [][2]string) Block {
	return Block{Kind: Table, Head: head, Rows: rows}
}
func Content() []Chapter {
	return []Chapter{
		{
			Title: "Qué es ezparking",
			Intro: "Gestión integral de un estacionamiento: ingresos, cobros, egresos y reportes.",
			Blocks: []Block{
				p("ezparking administra un único establecimiento con una única divisa. Registra la entrada de vehículos, calcula lo que corresponde cobrar según la tarifa vigente, y guarda todo el historial financiero con su auditoría."),
				sub("Qué hace"),
				bullets(
					"Registra ingresos con placa, tipo de vehículo y tarifa contratada.",
					"Calcula el importe con desglose por tramos y permite añadir penalidades.",
					"Registra cobros, anulaciones con motivo, salidas y retiros por fuga.",
					"Registra egresos del establecimiento y los resta del balance.",
					"Produce el balance del periodo y lo exporta en Excel, CSV y PDF.",
					"Vigila el negocio y avisa: coberturas vencidas, permanencias largas, ingresos fuera de horario, placas restringidas y estado de los respaldos.",
				),
				sub("Qué no hace"),
				bullets(
					"No necesita internet. Todo queda en el equipo.",
					"No envía datos a ningún servidor.",
					"No administra varios establecimientos ni varias divisas a la vez.",
					"No emite comprobantes fiscales: los reportes son de gestión interna.",
				),
				note("El historial no se borra. Un cobro o un egreso solo puede anularse con motivo, y la anulación queda registrada junto al asiento original. Es lo que permite confiar en el balance."),
			},
		},
		{
			Title: "Instalación",
			Intro: "Requisitos, formas de instalar y dónde quedan los datos.",
			Blocks: []Block{
				sub("Requisitos"),
				bullets(
					"Windows 10 o Windows 11.",
					"Microsoft Edge WebView2 Runtime. Windows 11 lo incluye; el instalador lo incorpora si falta.",
					"Unos 60 MB de espacio libre, más el que ocupen los datos y los respaldos.",
				),
				p("No hace falta instalar nada más: la base de datos y los datos de zonas horarias van dentro del ejecutable."),
				sub("Instalador"),
				steps(
					"Ejecuta el instalador y sigue los pasos.",
					"Windows puede mostrar un aviso de SmartScreen si el archivo no está firmado. Pulsa «Más información» y «Ejecutar de todas formas».",
					"Al terminar, abre ezparking desde el menú Inicio.",
				),
				sub("Versión portable"),
				steps(
					"Descomprime el ZIP donde quieras, incluso en una unidad USB.",
					"Ejecuta ezparking.exe. No requiere instalación.",
				),
				note("Los datos NO van en la carpeta del programa. Mover, desinstalar o reinstalar la aplicación no borra la información del negocio."),
				sub("Dónde quedan los datos"),
				p("Todo vive en la carpeta de datos de la aplicación, dentro de %APPDATA%\\ezparking. El capítulo «Tus datos» detalla cada subcarpeta."),
			},
		},
		{
			Title: "El primer arranque",
			Intro: "El asistente configura lo que se decide una sola vez.",
			Blocks: []Block{
				p("En una instalación nueva y sin movimientos aparece un asistente de cinco pasos. No se puede operar hasta completarlo: es la barrera que impide cobrar en una divisa equivocada."),
				steps(
					"El establecimiento: nombre y, si quieres, documento fiscal, dirección y teléfono. Aparecen en reportes y comprobantes.",
					"Región: país, zona horaria y divisa. La divisa y sus decimales se derivan del país; no se escriben a mano.",
					"Horario: 24 horas, lunes a sábado de 08:00 a 20:00, o el que ya esté definido.",
					"La primera tarifa: tipo de vehículo y precio por hora. Con una tarifa ya se puede registrar y cobrar.",
					"PIN de administrador opcional, y resumen antes de guardar.",
				),
				sub("Qué pasa con lo que no eliges"),
				p("Los tipos de vehículo que no seleccionaste quedan archivados, no borrados. Se restauran en Configuración -> Tipos de vehículo cuando les crees una tarifa. Las tarifas de ejemplo se retiran."),
				sub("Por qué la divisa se bloquea"),
				p("En cuanto existe el primer cobro o el primer egreso, la divisa queda fija para siempre. Si se pudiera cambiar después, el historial mezclaría importes en monedas distintas y el balance sumaría cifras que no son comparables."),
				note("Elige la divisa con cuidado en el paso 2. Es la única decisión del asistente que no se puede corregir una vez que empiezas a operar."),
				sub("Instalaciones que ya operaban"),
				p("Si la aplicación ya tenía vehículos, cobros o egresos, el asistente no aparece nunca. El sistema reconoce que el negocio está en marcha y no interrumpe el turno."),
			},
		},
		{
			Title: "El turno diario",
			Intro: "Registrar, cobrar, cerrar y buscar.",
			Blocks: []Block{
				sub("Registrar un ingreso"),
				steps(
					"Pulsa «Nuevo ingreso» o Ctrl+N.",
					"Elige el tipo de vehículo. Solo aparecen los que tienen tarifa activa.",
					"Escribe la placa. En bicicletas es opcional.",
					"Elige la tarifa. Si se contrata un periodo, la vista previa muestra hasta cuándo llega la cobertura y cuánto cuesta.",
					"Confirma. El registro queda con su código, con la forma T-000001.",
				),
				note("Si el instante cae fuera del horario laboral, aparece un aviso con el día y la ventana. Puedes cancelar o confirmar: el vehículo se registra igual y queda señalado para revisión."),
				sub("Cobrar"),
				steps(
					"Busca el vehículo y pulsa «Cobrar».",
					"Revisa el desglose: cada tramo aplicado y el tiempo de permanencia.",
					"Añade penalidades si corresponde.",
					"Elige el método de pago. Si no es efectivo, puedes anotar el número de operación.",
					"Confirma. El importe se recalcula con la hora exacta del cobro.",
				),
				p("Un doble clic no registra dos pagos: cada diálogo de cobro lleva una clave única que se reutiliza en los reintentos."),
				sub("Registrar la salida"),
				p("Hay dos modos, y se eligen en Configuración -> Operación:"),
				table([2]string{"Modo", "Qué ocurre al cobrar"}, [][2]string{
					{"Manual", "El vehículo sigue figurando dentro hasta que se confirme su salida física. Permite distinguir «ya pagó» de «ya se fue»."},
					{"Automático", "El cobro cierra también la permanencia. Más rápido, pero pierde esa distinción."},
				}),
				sub("Registrar un egreso"),
				steps(
					"Ve a Egresos y pulsa «Registrar egreso» o Ctrl+E.",
					"Escribe el concepto, elige la categoría y el importe.",
					"Confirma. Se registra con la hora actual y la divisa del establecimiento.",
				),
				sub("Corregir un vehículo antes del cobro"),
				p("Se puede cambiar placa, tipo, descripción y tarifa mientras no esté cobrado. La hora de ingreso es inmutable: es el dato sobre el que se calculó todo. Al cambiar la tarifa, la cobertura se recalcula desde esa misma hora."),
				sub("Buscar"),
				p("Ctrl+B lleva al buscador de Vehículos. Escribe parte de la placa y combina con «Solo dentro» para ver únicamente los que no han salido. Ctrl+K abre la paleta de comandos y encuentra cualquier módulo o acción escribiendo parte de su nombre."),
			},
		},
		{
			Title: "Tarifas",
			Intro: "Cómo se construye un precio y por qué no cambia el pasado.",
			Blocks: []Block{
				sub("Bloque y tramo recurrente"),
				p("Una tarifa es una lista ordenada de tramos. Hay dos clases:"),
				table([2]string{"Clase", "Cómo cobra"}, [][2]string{
					{"Bloque", "Un precio fijo por un tramo de tiempo. Un bloque de 60 minutos a 5 cobra 5, sean 10 o 60 minutos."},
					{"Recurrente", "Un precio por cada unidad que empieza. Recurrente de 60 minutos a 5 suma 5 por cada hora iniciada."},
				}),
				p("Se combinan. Un bloque para la primera hora y un recurrente para el resto es la tarifa más común."),
				sub("La fracción de tiempo"),
				table([2]string{"Política", "1 h 10 min con unidad de 60 min"}, [][2]string{
					{"Iniciada completa", "Se cobra como 2 horas."},
					{"Proporcional", "Se cobra 1 hora más la fracción exacta de la segunda."},
				}),
				note("La política de fracción solo aplica a tramos recurrentes. En un bloque el precio es fijo, así que no cambia nada."),
				sub("El último tramo debe cubrir todo"),
				p("Si la tarifa se queda sin tramos antes de que termine la permanencia, no habría precio para ese tiempo. El sistema no lo permite. Termina con un tramo recurrente, que se repite indefinidamente, o con un bloque marcado «repetir»."),
				sub("Límite por minutos o por hora fija"),
				p("Un bloque puede terminar tras una cantidad de minutos, o a una hora fija del reloj local. La hora fija admite «día siguiente» para tarifas nocturnas: un bloque hasta las 08:00 del día siguiente cubre la noche."),
				sub("Versiones: cambiar el precio no altera el pasado"),
				p("Cada ingreso congela la tarifa vigente en ese instante. Cambiar el precio publica una versión nueva: los vehículos ya registrados siguen con su versión original y los cobros pasados no se recalculan."),
				note("Por eso una tarifa con historial se archiva en lugar de borrarse. Los reportes conservan el dato con el que se calculó cada importe."),
				sub("Retirar una tarifa o un tipo"),
				steps(
					"Si está activo, desactívalo primero con la casilla de Estado.",
					"Si tiene vehículos dentro usándolo, registra su salida o cobro antes de retirarlo.",
					"Si ya tiene historial, se archiva: sale de la lista pero el dato se conserva.",
					"Si nunca se usó, se elimina definitivamente.",
				),
				p("Lo archivado puede restaurarse desde la pestaña «Archivados»."),
			},
		},
		{
			Title: "Cuando algo no sale como esperas",
			Intro: "Los mensajes del sistema y qué hacer con ellos.",
			Blocks: []Block{
				sub("«La placa ya está dentro»"),
				p("Hay un vehículo con esa placa sin salida registrada. El sistema impide dos permanencias abiertas para la misma placa."),
				steps(
					"Busca la placa con «Solo dentro» activado.",
					"Si el vehículo ya se fue, registra su salida o su cobro.",
					"Si fue un error de tipeo, edita la placa del registro anterior.",
					"Vuelve a registrar el ingreso.",
				),
				sub("Un vehículo en rojo: «Fuera de horario»"),
				p("Se registró fuera del horario laboral definido en Configuración -> Horarios. Es informativo: no impide cobrar ni registrar la salida. Si el horario está mal definido, corrígelo; la marca de los ingresos ya registrados se conserva."),
				sub("«Fuga»"),
				p("El vehículo se retiró sin pagar y se registró el retiro por fuga. Es un aviso crítico: aparece en la campana y en el reporte del periodo. El registro queda con su hora, su placa y quien lo registró."),
				sub("Elijo un tipo y no aparece ninguna tarifa"),
				p("Ese tipo no tiene tarifa activa. Ve a Tarifas y crea una para ese tipo, o una tarifa «para todos los tipos». Al volver al diálogo de ingreso, el tipo ya la ofrecerá."),
				sub("«La placa está en lista negra»"),
				p("La placa está restringida y el aviso muestra el motivo registrado. Si decides aceptarlo, pulsa «Registrar de todos modos»: esa confirmación queda en la auditoría. Para quitar la restricción, retira la placa en Lista negra."),
				sub("Anulé un cobro por error"),
				p("Una anulación no se puede deshacer: es un asiento contable, no un borrado. El vehículo volvió a «Pendiente - Dentro» y el tiempo sigue contando desde el ingreso original. Registra un nuevo cobro; el importe se calculará con la permanencia acumulada."),
				note("El cobro original y su anulación quedan ambos en el historial. El balance resta la anulación, así que no se cuenta dos veces."),
				sub("La suma de la tabla no coincide con la utilidad"),
				p("Casi siempre es el interruptor «Incluir anulados» en Reportes. Los anulados se muestran solo para consulta y no forman parte del balance. El archivo exportado siempre los excluye, para que cuadre."),
			},
		},
		{
			Title: "Tus datos",
			Intro: "Dónde viven, cómo se protegen y cómo se recuperan.",
			Blocks: []Block{
				sub("La carpeta de datos"),
				p("Todo queda en %APPDATA%\\ezparking, en el equipo. No se envía nada a internet."),
				table([2]string{"Elemento", "Qué contiene"}, [][2]string{
					{"ezparking.db", "La base con todo el historial."},
					{"backups", "Copias de seguridad automáticas."},
					{"exports", "Reportes exportados en Excel, CSV y PDF."},
					{"soporte", "Reportes de soporte descargados."},
					{"logs", "Registro técnico de fallos."},
				}),
				sub("Cuándo se respalda"),
				bullets(
					"Al abrir la aplicación, si la última copia es más antigua que el intervalo configurado.",
					"Cada cierto tiempo mientras está abierta: 60 minutos por defecto, configurable de 5 a 1440.",
					"Al cerrar la aplicación, si hubo movimientos.",
				),
				p("Si no hubo cambios desde la última copia, el ciclo se omite. Dejar la aplicación abierta un fin de semana no genera decenas de archivos iguales. La cantidad de copias conservadas también se configura."),
				sub("Restaurar una copia"),
				p("En Configuración -> Respaldos. Es la única operación que reemplaza el historial, así que tiene varias barreras."),
				steps(
					"Elige la copia y pulsa «Restaurar».",
					"Escribe la palabra RESTAURAR y el PIN si está configurado.",
					"La aplicación crea antes una copia del estado actual, para poder volver atrás.",
					"Cierra y vuelve a abrir la aplicación: la restauración se aplica al arrancar, con la base cerrada.",
				),
				note("Se aplica al reiniciar a propósito. Reemplazar el archivo con la base abierta es la forma más rápida de corromper el historial. El resultado, aplicado o fallido, aparece en la campana al abrir."),
				sub("Exportar reportes"),
				p("El archivo incluye todos los movimientos activos del periodo elegido, sin los filtros de pantalla. Es deliberado: el archivo tiene que cuadrar con el balance del periodo. Los filtros sirven para explorar, no para recortar el archivo oficial."),
				sub("El registro técnico"),
				p("Solo se registra lo inesperado: fallos no previstos y errores de la interfaz. Los rechazos que la aplicación ya explica en pantalla no se registran. Se conservan cinco archivos como máximo; el de la sesión en curso se llama latest.log."),
			},
		},
		{
			Title: "Pedir soporte",
			Intro: "Qué enviar para que el problema se pueda entender y corregir.",
			Blocks: []Block{
				steps(
					"Ve a Configuración -> Ayuda y soporte.",
					"Escribe con tus palabras qué intentabas hacer y qué ocurrió. Si puedes, indica la hora aproximada.",
					"Descarga el reporte.",
					"Adjúntalo al correo de soporte tal cual, sin editarlo.",
				),
				sub("Qué contiene el reporte"),
				bullets(
					"Tu descripción de lo que pasó, primero.",
					"La versión exacta de la aplicación y el proveedor.",
					"La zona horaria del establecimiento.",
					"Los mensajes técnicos, de lo más reciente a lo más antiguo.",
				),
				note("El reporte no contiene cobros, importes ni reportes financieros. Puedes abrirlo antes de enviarlo: es un archivo de texto plano."),
				sub("Mientras esperas respuesta"),
				bullets(
					"La aplicación sigue funcionando: un aviso no impide cobrar ni registrar.",
					"Tus datos están protegidos por las copias automáticas.",
					"Si algo se cerró de golpe, vuelve a abrir la aplicación y descarga el reporte enseguida.",
				),
				p("Los datos de contacto vigentes están en la página de soporte, accesible desde el mismo panel. Así no hace falta actualizar la aplicación si cambian."),
			},
		},
		{
			Title: "Atajos de teclado",
			Intro: "Pensados para operar sin soltar el teclado durante el turno.",
			Blocks: []Block{
				sub("Buscar y navegar"),
				table([2]string{"Teclas", "Acción"}, [][2]string{
					{"Ctrl + K", "Paleta de comandos: encuentra cualquier módulo o acción."},
					{"Ctrl + 1", "Panel"},
					{"Ctrl + 2", "Vehículos"},
					{"Ctrl + 3", "Egresos"},
					{"Ctrl + 4", "Tarifas"},
					{"Ctrl + 5", "Lista negra"},
					{"Ctrl + 6", "Reportes"},
					{"Ctrl + 7", "Configuración"},
				}),
				sub("Operación"),
				table([2]string{"Teclas", "Acción"}, [][2]string{
					{"Ctrl + N", "Registrar un nuevo ingreso."},
					{"Ctrl + B", "Buscar por placa en Vehículos."},
					{"Ctrl + E", "Registrar un egreso."},
					{"Ctrl + L", "Agregar placa a lista negra."},
					{"Ctrl + Shift + N", "Abrir la bandeja de notificaciones."},
				}),
				sub("Ayuda y cierre"),
				table([2]string{"Teclas", "Acción"}, [][2]string{
					{"F1", "Atajos de teclado."},
					{"Ctrl + F1", "Guía de uso dentro de la aplicación."},
					{"Esc", "Cerrar la capa abierta."},
					{"Tab / Shift + Tab", "Recorrer los campos. El foco no sale del diálogo."},
				}),
				note("Los atajos con letras no se disparan mientras escribes en un campo. Las combinaciones de edición (copiar, pegar, deshacer) funcionan siempre."),
			},
		},
		{
			Title: "Glosario",
			Intro: "Los términos que usa la aplicación.",
			Blocks: []Block{
				table([2]string{"Término", "Qué significa"}, [][2]string{
					{"Registro", "El código de una estancia, con la forma T-000001."},
					{"Estancia", "La permanencia de un vehículo desde su ingreso hasta su salida."},
					{"Cobertura", "El periodo contratado al ingresar. Al superarlo, el tiempo se cobra aparte."},
					{"Tramo", "Cada pieza de una tarifa: un bloque o un recurrente."},
					{"Snapshot", "La copia congelada de la tarifa en el instante del ingreso."},
					{"Penalidad", "Un importe fijo que se añade al cobro por una incidencia."},
					{"Anulación", "Un asiento negativo que revierte un cobro o un egreso, con motivo."},
					{"Retiro por fuga", "La salida de un vehículo sin pagar."},
					{"Incidencia", "La marca de revisión de un registro: fuera de horario o fuga."},
					{"Archivar", "Retirar un dato de la operación conservando su historial."},
					{"Utilidad", "Ingresos netos menos egresos del periodo."},
					{"Auditoría", "El registro de quién hizo qué y cuándo. No se puede editar."},
				}),
			},
		},
	}
}
