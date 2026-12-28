export type Answer = {
  text?: string;
  steps?: string[];
  note?: string;
};

export type Topic = {
  id: string;
  q: string;
  keywords: string;
  answer: Answer;
};

export type Section = {
  id: string;
  title: string;
  icon: string;
  summary: string;
  topics: Topic[];
};

export const SECTIONS: Section[] = [
  {
    id: "start",
    title: "Primeros pasos",
    icon: "🚀",
    summary: "Lo que se decide una sola vez, al instalar.",
    topics: [
      {
        id: "wizard",
        q: "¿Qué configura el asistente de primer arranque?",
        keywords: "asistente onboarding inicio instalar primera vez configuracion inicial",
        answer: {
          text: "Aparece solo en una instalación nueva y sin movimientos. Son cinco pasos y deja el establecimiento listo para registrar y cobrar.",
          steps: [
            "Nombre del establecimiento y datos fiscales opcionales: aparecen en reportes y comprobantes.",
            "País, zona horaria y divisa. La divisa y sus decimales se derivan del país.",
            "Horario de atención: 24 horas, lunes a sábado de 08:00 a 20:00, o el que ya esté definido.",
            "La primera tarifa: tipo de vehículo y precio por hora.",
            "PIN de administrador opcional y resumen antes de guardar.",
          ],
          note: "Los tipos de vehículo que no elijas quedan archivados, no borrados. Se restauran en Configuración → Tipos de vehículo cuando les crees una tarifa.",
        },
      },
      {
        id: "currency-lock",
        q: "¿Por qué la divisa ya no se puede cambiar?",
        keywords: "divisa moneda bloqueada cambiar dolares soles pen usd currency",
        answer: {
          text: "En cuanto existe el primer cobro o el primer egreso, la divisa queda fija. Es una protección, no un límite arbitrario.",
          note: "Si se pudiera cambiar después, el historial mezclaría importes en monedas distintas y el balance sumaría cifras que no son comparables. La divisa se elige una vez, antes de operar.",
        },
      },
      {
        id: "timezone",
        q: "¿Para qué sirve la zona horaria del establecimiento?",
        keywords: "zona horaria timezone hora utc lima bogota horario",
        answer: {
          text: "Define la hora local de todo lo que se registra: ingresos, cobros, cortes de tarifa y avisos de fuera de horario.",
          note: "Los importes se guardan en UTC y se muestran en la zona del establecimiento. Cambiarla no altera los importes ya cobrados, pero sí cómo se leen las horas.",
        },
      },
      {
        id: "pin",
        q: "¿Qué protege el PIN de administrador?",
        keywords: "pin contraseña clave seguridad proteger administrador",
        answer: {
          text: "Protege las acciones que no se pueden deshacer y el acceso a Configuración.",
          steps: [
            "Anular un cobro.",
            "Anular un egreso.",
            "Entrar a Configuración: se pide en cada entrada, no una sola vez por sesión.",
          ],
          note: "Se guarda con hash, nunca en claro. Si se olvida, no hay forma de recuperarlo: hay que quitarlo desde una sesión ya desbloqueada.",
        },
      },
      {
        id: "operator",
        q: "¿Dónde se define quién está operando?",
        keywords: "operador nombre turno quien auditoria usuario",
        answer: {
          text: "En Configuración → Negocio, campo «Nombre del operador».",
          note: "Ese nombre queda en la auditoría de cada ingreso, cobro, anulación y egreso. Sin él, el registro no permite saber quién hizo qué.",
        },
      },
    ],
  },
  {
    id: "shift",
    title: "El turno diario",
    icon: "🚗",
    summary: "Registrar, cobrar, cerrar y buscar.",
    topics: [
      {
        id: "entry",
        q: "¿Cómo registro un ingreso?",
        keywords: "ingreso registrar entrada nuevo vehiculo alta placa",
        answer: {
          steps: [
            "Pulsa «Nuevo ingreso» o Ctrl+N.",
            "Elige el tipo de vehículo. Solo aparecen los que tienen tarifa activa.",
            "Escribe la placa. En bicicletas es opcional.",
            "Elige la tarifa. Si contratás un periodo, la vista previa muestra hasta cuándo llega la cobertura y cuánto cuesta.",
            "Confirma. El registro queda con su código T-000000.",
          ],
          note: "Si el instante cae fuera del horario laboral, aparece un aviso con el día y la ventana. Puedes cancelar o confirmar: el vehículo se registra igual y queda señalado para revisión.",
        },
      },
      {
        id: "charge",
        q: "¿Cómo cobro un vehículo?",
        keywords: "cobrar cobro pago pagar tarifa penalidad metodo",
        answer: {
          steps: [
            "Busca el vehículo y pulsa «Cobrar».",
            "Revisa el desglose: muestra cada tramo aplicado y el tiempo de permanencia.",
            "Añade penalidades si corresponde.",
            "Elige el método de pago. Si no es efectivo, puedes anotar el número de operación.",
            "Confirma. El importe se recalcula con la hora exacta del cobro.",
          ],
          note: "Un doble clic no registra dos pagos: cada diálogo de cobro lleva una clave única que se reutiliza en los reintentos.",
        },
      },
      {
        id: "exit",
        q: "El vehículo ya pagó pero sigue figurando dentro",
        keywords: "salida sigue dentro pagado pendiente manual automatico exit mode",
        answer: {
          text: "Es el modo de salida manual, y es deliberado: cobrar y retirarse son dos hechos distintos.",
          steps: [
            "Cuando el vehículo se retira físicamente, pulsa «Registrar salida».",
            "Si prefieres que el cobro cierre también la permanencia, cambia a modo automático en Configuración → Operación.",
          ],
          note: "El modo manual permite distinguir «ya pagó» de «ya se fue». El automático es más rápido pero pierde esa distinción.",
        },
      },
      {
        id: "expense",
        q: "¿Cómo registro un gasto del establecimiento?",
        keywords: "egreso gasto luz agua sueldo reparacion categoria",
        answer: {
          steps: [
            "Ve a Egresos y pulsa «Registrar egreso» o Ctrl+E.",
            "Escribe el concepto, elige la categoría y el importe.",
            "Confirma. Se registra con la hora actual y la divisa del establecimiento.",
          ],
          note: "Un egreso no se borra: solo se anula con motivo, y la anulación queda en la auditoría.",
        },
      },
      {
        id: "search",
        q: "¿Cómo encuentro un vehículo rápido?",
        keywords: "buscar placa filtro encontrar vehiculo search",
        answer: {
          steps: [
            "Ctrl+B lleva directo al buscador de Vehículos.",
            "Escribe parte de la placa: el filtro se aplica mientras escribes.",
            "Combina con «Solo dentro» para ver únicamente los que no han salido.",
          ],
          note: "Ctrl+K abre la paleta de comandos: encuentras cualquier módulo o acción escribiendo parte de su nombre.",
        },
      },
      {
        id: "edit",
        q: "¿Puedo corregir un vehículo ya registrado?",
        keywords: "editar corregir placa tipo tarifa cambiar antes cobro",
        answer: {
          text: "Sí, mientras no esté cobrado. Se puede cambiar placa, tipo, descripción y tarifa.",
          note: "La hora de ingreso es inmutable: es el dato sobre el que se calculó todo. Al cambiar la tarifa, la cobertura se recalcula desde esa misma hora.",
        },
      },
    ],
  },
  {
    id: "trouble",
    title: "Cuando algo no sale como esperas",
    icon: "🧭",
    summary: "Los mensajes del sistema y qué hacer con ellos.",
    topics: [
      {
        id: "plate-duplicate",
        q: "«La placa ya está dentro»",
        keywords: "placa duplicada ya dentro repetida error ingreso",
        answer: {
          text: "Hay un vehículo con esa placa que todavía no tiene salida registrada. No es un fallo: es el sistema impidiendo dos permanencias abiertas para la misma placa.",
          steps: [
            "Busca la placa en Vehículos con «Solo dentro» activado.",
            "Si el vehículo ya se fue, registra su salida o su cobro.",
            "Si fue un error de tipeo, edita la placa del registro anterior.",
            "Vuelve a registrar el ingreso.",
          ],
        },
      },
      {
        id: "out-of-hours",
        q: "Un vehículo aparece en rojo como «Fuera de horario»",
        keywords: "rojo fuera horario incidencia noche domingo cerrado",
        answer: {
          text: "Se registró fuera del horario laboral definido en Configuración → Horarios. Es informativo: no impide cobrar ni registrar la salida.",
          steps: [
            "Si el horario está mal definido, corrígelo en Configuración → Horarios.",
            "Si el ingreso fue legítimo fuera de turno, no hay nada que hacer: la marca es solo para revisión.",
          ],
          note: "La marca se guarda en el momento del ingreso. Cambiar el horario después no borra las marcas ya registradas.",
        },
      },
      {
        id: "theft",
        q: "¿Qué significa «Fuga»?",
        keywords: "fuga robo salio sin pagar retiro incidente",
        answer: {
          text: "El vehículo se retiró sin pagar y se registró el retiro por fuga. Es un aviso crítico: aparece en la campana y en el reporte del periodo.",
          note: "El registro no se borra. Queda con su hora, su placa y quien lo registró, para poder reclamarlo o reportarlo.",
        },
      },
      {
        id: "no-tariff",
        q: "Elijo un tipo de vehículo y no aparece ninguna tarifa",
        keywords: "sin tarifa tipo no aparece vacio desplegable",
        answer: {
          text: "Ese tipo no tiene ninguna tarifa activa. Sin tarifa no se puede registrar un ingreso.",
          steps: [
            "Ve a Tarifas y crea una para ese tipo.",
            "O crea una tarifa «para todos los tipos», que aplica a cualquiera.",
            "Vuelve al diálogo de ingreso: el tipo ya ofrecerá la tarifa.",
          ],
        },
      },
      {
        id: "blacklist",
        q: "«La placa está en lista negra»",
        keywords: "lista negra restringida veto bloqueada placa advertencia",
        answer: {
          text: "La placa está restringida y el aviso muestra el motivo registrado.",
          steps: [
            "Lee el motivo: puede ser una deuda, un incidente o una decisión del administrador.",
            "Si decides aceptarlo de todos modos, pulsa «Registrar de todos modos». Esa confirmación queda en la auditoría.",
            "Para quitar la restricción, ve a Lista negra y retira la placa.",
          ],
        },
      },
      {
        id: "void-mistake",
        q: "Anulé un cobro por error",
        keywords: "anular anule error deshacer revertir cobro equivocado",
        answer: {
          text: "Una anulación no se puede deshacer: es un asiento contable, no un borrado.",
          steps: [
            "El vehículo volvió a «Pendiente · Dentro» y el tiempo sigue contando desde el ingreso original.",
            "Registra un nuevo cobro. El importe se calculará con la permanencia acumulada.",
          ],
          note: "El cobro original y su anulación quedan ambos en el historial. El balance del periodo resta la anulación, así que no se cuenta dos veces.",
        },
      },
      {
        id: "already-paid",
        q: "No me deja cobrar un vehículo",
        keywords: "no puedo cobrar ya cobrado pagado bloqueado",
        answer: {
          text: "Las causas posibles, en orden de frecuencia:",
          steps: [
            "Ya tiene un cobro activo. Si necesitas rehacerlo, anula el anterior con motivo.",
            "La tarifa con la que ingresó se archivó. El snapshot del ingreso sigue siendo válido, así que esto no debería bloquear: si ocurre, revisa el aviso concreto.",
            "El vehículo ya tiene salida registrada. Un vehículo retirado no admite cobros nuevos.",
          ],
        },
      },
      {
        id: "totals-mismatch",
        q: "La suma de la tabla no coincide con la utilidad del balance",
        keywords: "balance no cuadra suma diferencia anulados reportes total",
        answer: {
          text: "Casi siempre es el interruptor «Incluir anulados» en Reportes.",
          note: "Los anulados se muestran solo para consulta y no forman parte del balance. Al incluirlos, la tabla suma importes que el balance excluye. El archivo exportado siempre excluye anulados, para que cuadre con el balance.",
        },
      },
    ],
  },
  {
    id: "tariffs",
    title: "Tarifas",
    icon: "💲",
    summary: "Cómo se construye un precio y por qué no cambia el pasado.",
    topics: [
      {
        id: "tier-kinds",
        q: "¿Qué diferencia hay entre un bloque y un tramo recurrente?",
        keywords: "bloque recurrente tramo tarifa tipo diferencia",
        answer: {
          text: "Un bloque cobra un precio fijo por un tramo de tiempo. Un recurrente cobra por cada unidad que empieza.",
          steps: [
            "Bloque de 60 min a S/ 5: las primeras horas cuestan 5, sin importar si fueron 10 o 60 minutos.",
            "Recurrente de 60 min a S/ 5: cada hora iniciada suma 5.",
            "Se combinan: un bloque para la primera hora y un recurrente para el resto es la tarifa más común.",
          ],
        },
      },
      {
        id: "fraction",
        q: "«Fracción iniciada completa» y «proporcional»",
        keywords: "fraccion iniciada completa proporcional redondeo minutos",
        answer: {
          text: "Decide qué pasa con una unidad de tiempo que quedó a medias.",
          steps: [
            "Iniciada completa: 1 h 10 min con unidad de 60 min se cobra como 2 horas.",
            "Proporcional: se cobra 1 hora más la fracción exacta de la segunda.",
          ],
          note: "Solo aplica a tramos recurrentes. En un bloque el precio es fijo, así que la fracción no cambia nada.",
        },
      },
      {
        id: "last-tier",
        q: "«El último tramo debe cubrir todo el tiempo restante»",
        keywords: "ultimo tramo cubrir total restante error tarifa no total",
        answer: {
          text: "Si la tarifa se queda sin tramos antes de que termine la permanencia, no habría precio para ese tiempo. El sistema no lo permite.",
          steps: [
            "Termina con un tramo recurrente, que se repite indefinidamente.",
            "O con un bloque marcado «repetir», que vuelve a aplicarse desde donde quedó.",
          ],
        },
      },
      {
        id: "versions",
        q: "Cambié el precio. ¿Afecta a los vehículos que ya están dentro?",
        keywords: "version precio cambiar afecta historial snapshot pasado",
        answer: {
          text: "No. Cada ingreso congela la tarifa vigente en ese instante.",
          note: "Cambiar el precio publica una versión nueva. Los vehículos ya registrados siguen con su versión original, y los cobros pasados no se recalculan. Por eso una tarifa con historial se archiva en lugar de borrarse.",
        },
      },
      {
        id: "retire",
        q: "¿Por qué no puedo borrar una tarifa o un tipo?",
        keywords: "borrar eliminar tarifa tipo archivar activo dentro",
        answer: {
          text: "Hay tres reglas, y las tres protegen el historial:",
          steps: [
            "Está activo: desactívalo primero con la casilla de Estado.",
            "Tiene vehículos dentro usándolo: registra su salida o cobro antes de retirarlo.",
            "Ya tiene historial: se archiva, no se borra. Los reportes conservan el dato con el que se calculó cada importe.",
          ],
          note: "Lo archivado puede restaurarse. Solo se elimina definitivamente lo que nunca se usó.",
        },
      },
    ],
  },
  {
    id: "data",
    title: "Tus datos",
    icon: "🛡️",
    summary: "Dónde viven, cómo se protegen y cómo se recuperan.",
    topics: [
      {
        id: "where",
        q: "¿Dónde se guardan los datos?",
        keywords: "donde datos carpeta appdata ruta base archivos",
        answer: {
          text: "Todo queda en el equipo, en la carpeta de datos de la aplicación. No se envía nada a internet.",
          steps: [
            "ezparking.db — la base con todo el historial.",
            "backups — copias de seguridad automáticas.",
            "exports — reportes exportados en Excel, CSV y PDF.",
            "soporte — reportes de soporte descargados.",
            "logs — registro técnico de fallos.",
          ],
          note: "Mover o reinstalar el programa no borra los datos: viven fuera de la carpeta de la aplicación.",
        },
      },
      {
        id: "backups",
        q: "¿Cuándo se hacen las copias de seguridad?",
        keywords: "respaldo backup automatico copia cuando intervalo",
        answer: {
          text: "Solas, sin que nadie tenga que acordarse.",
          steps: [
            "Al abrir la aplicación, si la última copia es más antigua que el intervalo configurado.",
            "Cada cierto tiempo mientras está abierta: 60 minutos por defecto, configurable de 5 a 1440.",
            "Al cerrar la aplicación, si hubo movimientos.",
          ],
          note: "Si no hubo cambios desde la última copia, el ciclo se omite. Dejar la aplicación abierta un fin de semana no genera decenas de archivos iguales.",
        },
      },
      {
        id: "restore",
        q: "¿Cómo restauro una copia de seguridad?",
        keywords: "restaurar recuperar backup volver atras perder datos",
        answer: {
          text: "En Configuración → Respaldos. Es la única operación que reemplaza el historial, así que tiene varias barreras.",
          steps: [
            "Elige la copia y pulsa «Restaurar».",
            "Escribe la palabra RESTAURAR y el PIN si está configurado.",
            "La aplicación crea antes una copia del estado actual, para poder volver atrás.",
            "Cierra y vuelve a abrir la aplicación: la restauración se aplica al arrancar, con la base cerrada.",
          ],
          note: "Se aplica al reiniciar a propósito: reemplazar el archivo con la base abierta es la forma más rápida de corromper el historial. El resultado aparece en la campana al abrir.",
        },
      },
      {
        id: "exports",
        q: "¿Qué incluye un reporte exportado?",
        keywords: "exportar excel csv pdf reporte archivo descargar",
        answer: {
          text: "Todos los movimientos activos del periodo elegido, sin los filtros de pantalla.",
          note: "Es deliberado: el archivo tiene que cuadrar con el balance del periodo. Los filtros de pantalla sirven para explorar, no para recortar el archivo oficial. Los anulados se excluyen siempre.",
        },
      },
      {
        id: "support",
        q: "Algo falla. ¿Qué envío a soporte?",
        keywords: "soporte ayuda fallo error reporte enviar correo",
        answer: {
          steps: [
            "Ve a Configuración → Ayuda y soporte.",
            "Escribe con tus palabras qué intentabas hacer y qué ocurrió. Si puedes, la hora aproximada.",
            "Descarga el reporte y adjúntalo al correo tal cual.",
          ],
          note: "El reporte incluye tu descripción, la versión exacta y los mensajes técnicos. No contiene cobros, importes ni reportes financieros. Puedes abrirlo antes de enviarlo.",
        },
      },
      {
        id: "logs",
        q: "¿Qué se registra en el log técnico?",
        keywords: "log registro tecnico fallos errores privacy",
        answer: {
          text: "Solo lo inesperado: fallos que no estaban previstos y errores de la interfaz.",
          note: "Los rechazos que la aplicación ya explica en pantalla —placa duplicada, PIN incorrecto— no se registran: el aviso cumple la función y el log queda limpio para lo que de verdad importa. Se conservan cinco archivos como máximo; el de la sesión en curso se llama latest.log.",
        },
      },
    ],
  },
];

export const TOTAL_TOPICS = SECTIONS.reduce((n, s) => n + s.topics.length, 0);

// searchTopics busca en la pregunta, las palabras clave y el propio texto de la
// respuesta: quien no sabe cómo se llama el problema debe poder encontrarlo
// escribiendo lo que ve en pantalla.
export function searchTopics(query: string): Array<{ section: Section; topic: Topic }> {
  const q = query.trim().toLowerCase();
  const out: Array<{ section: Section; topic: Topic }> = [];
  for (const section of SECTIONS) {
    for (const topic of section.topics) {
      if (!q) {
        out.push({ section, topic });
        continue;
      }
      const hay = [
        topic.q, topic.keywords, topic.answer.text ?? "",
        ...(topic.answer.steps ?? []), topic.answer.note ?? "",
        section.title,
      ].join(" ").toLowerCase();
      if (hay.includes(q)) out.push({ section, topic });
    }
  }
  return out;
}