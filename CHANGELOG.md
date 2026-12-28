# Changelog

## v1.0.0-beta — 2026-12-28

Primera versión distribuible.

### Funcionalidad
- Gestión de estacionamientos: ingresos, cobros, egresos, anulaciones y salidas.
- Tarifas por hora, por bloque y por hora fija, con tramos recurrentes y política de fracción.
- Versionado inmutable de tarifas: cambiar el precio no recalcula el pasado.
- Ciclo de vida completo de catálogos: activos, inactivos, archivados, con restauración.
- Lista negra de placas con motivo, auditoría y confirmación explícita.
- Balance del periodo con exportación a Excel, CSV y PDF.
- Modo de salida manual o automático configurable.

### Notificaciones
- Evaluador de seis eventos: periodo vencido, fuera de horario, permanencia prolongada, fuga, lista negra, respaldo fallido.
- Bandeja con gravedad (crítico / aviso), lectura persistente y descarte.
- Campana en el menú lateral con contador en vivo.

### Seguridad
- PIN de administrador (bcrypt) para anulaciones y entrada a Configuración.
- Asistente de primer arranque bloqueante: impide cobrar en una divisa equivocada.
- Divisa bloqueada en cuanto existe el primer movimiento financiero.

### Confiabilidad
- Respaldos automáticos: al arranque, cada intervalo configurable, al cierre.
- Restauración con copia previa y aplicación al siguiente arranque.
- Registro técnico con rotación y tope de 5 archivos; solo captura lo inesperado.
- Panel de Ayuda y soporte con descarga de reporte para el desarrollador.

### Operación
- Paleta de comandos (Ctrl+K), atajos por módulo (Ctrl+1..7) y de operación.
- Foco atrapado en todos los diálogos, navegación por teclado completa.
- Nombre del operador configurable, propagado a toda la auditoría.
- Manual del administrador integrado en PDF y texto plano.

### Instalación
- Instalador Windows y versión portable.
- Datos en `%APPDATA%\ezparking`, nunca en la carpeta del programa.
- Datos del negocio permanecen tras desinstalar y reinstalar.

### Notas
- Idioma: español. Más idiomas próximamente.
- Los contactos de soporte se configuran al publicar la landing page.