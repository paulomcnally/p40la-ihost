# 📋 Especificaciones Técnicas

Este directorio contiene todas las especificaciones técnicas del proyecto `p40la-ihost`.

## 📊 Resumen

| Métrica | Valor |
|---------|-------|
| **Total de specs** | 190 |
| **En draft** | 0 🟡 |
| **Pending execution** | 0 🔵 |
| **In progress** | 0 🟣 |
| **Pending release** | 0 🟠 |
| **Released** | 190 🟢 |
| **Canceladas** | 0 ⚫ |
| **Último ID usado** | SPEC-192 |

---

## 📑 Índice de Specifications

| ID | Título | Estado | Fecha Creación | Autor |
|----|--------|--------|----------------|-------|
| SPEC-001 | Infraestructura de Despliegue en SONOFF iHost: Docker, Volumen de Datos y Multi-Arquitectura | released | 2026-08-12 | p40la-ihost-team |
| SPEC-002 | Configuración de usuario y login | released | 2026-08-12 | p40la-ihost-team |
| SPEC-003 | Cambio de puerto por defecto a 8088 | released | 2026-08-12 | p40la-ihost-team |
| SPEC-004 | Dashboard con Sidebar, Header, i18n, Settings estilo iOS, Iconos, Home/Casa y Módulo de Servicios con Facturas | released | 2026-08-12 | p40la-ihost-team |
| SPEC-005 | Migración del Frontend a React + Tailwind CSS | released | 2026-08-13 | p40la-ihost-team |
| SPEC-006 | Corrección de validación de iconos y selector modal con búsqueda para servicios | released | 2026-08-15 | p40la-ihost-team |
| SPEC-007 | Formulario de facturas: ocultar mes para servicios anuales | released | 2026-08-15 | p40la-ihost-team |
| SPEC-008 | Sistema de facturación automática: monto fijo/variable y generación programada | released | 2026-08-15 | p40la-ihost-team |
| SPEC-009 | Módulo de Instituciones, Analizadores de Documentos y Extracción Automática de Facturas | released | 2026-08-15 | p40la-ihost-team |
| SPEC-010 | Integración de Specs con GitHub Issues para Gestión Asíncrona y Multi-Agente | released | 2026-08-15 | paulomcnally |
| SPEC-011 | Soporte Responsive para Dispositivos Móviles | released | 2026-08-15 | paulomcnally |
| SPEC-012 | Analizador de facturas Claro: internet residencial e internet móvil | released | 2026-08-15 | paulomcnally |
| SPEC-013 | Mejora de UI para gestión de analizadores en instituciones | released | 2026-08-15 | paulomcnally |
| SPEC-014 | UI de subida de facturas con análisis automático + fix overflow BillsPage | released | 2026-08-15 | paulomcnally |
| SPEC-015 | CI/CD con GitHub Actions: build multi-arch por tag | released | 2026-08-15 | paulomcnally |
| SPEC-016 | Permitir borrar el campo día de facturación con validación por toast | released | 2026-08-15 | paulomcnally |
| SPEC-017 | Responsive BillsPage: tabla en desktop, cards en móvil | released | 2026-08-15 | p40la-ihost-team |
| SPEC-018 | Estado de pago dinámico en cards de servicios | released | 2026-08-15 | paulomcnally |
| SPEC-019 | Analizador de facturas DISNORTE-DISSUR | released | 2026-08-15 | paulomcnally |
| SPEC-020 | Fix posición del label de estado en cards de Bills | released | 2026-08-15 | p40la-ihost-team |
| SPEC-021 | Sobrescribir bill existente cuando el analizador extrae datos | released | 2026-08-15 | p40la-ihost-team |
| SPEC-022 | Loading states en listas de casas y servicios | released | 2026-08-15 | p40la-ihost-team |
| SPEC-023 | Modal del analizador: deshabilitar cierre al hacer click fuera | released | 2026-08-15 | p40la-ihost-team |
| SPEC-024 | Módulo CRUD de Autos | released | 2026-08-16 | p40la-ihost-team |
| SPEC-025 | Página Show de Autos con Seguros + Vigencia y Estado en Servicios | released | 2026-08-16 | p40la-ihost-team |
| SPEC-026 | Categorías de Instituciones con Seed y Filtro de Seguros | released | 2026-08-16 | paulomcnally |
| SPEC-027 | Script de release automático para Docker Hub con bump de versión | released | 2026-08-16 | paulomcnally |
| SPEC-028 | Extensión de campos para autos y pólizas de seguro | released | 2026-08-16 | p40la-ihost-team |
| SPEC-029 | Sistema de Envío de Mails y Alertas Diarias de Seguros Vencidos | released | 2026-08-16 | paulomcnally |
| SPEC-030 | Email informativo al generar factura automática | released | 2026-08-16 | paulomcnally |
| SPEC-031 | Resumen diario de facturas pendientes por email | released | 2026-08-16 | paulomcnally |
| SPEC-032 | Sección Alertas en Configuraciones con toggles por funcionalidad de mail | released | 2026-08-16 | paulomcnally |
| SPEC-033 | Alertas multicanal con Voice Monkey (Alexa): sistema robusto de alertas con formato mail y voz | released | 2026-08-16 | paulomcnally |
| SPEC-034 | Estado Configurado y botón Reconfigurar para SMTP (mirror UI de Voice Monkey) | released | 2026-08-16 | paulomcnally |
| SPEC-035 | Destinatarios con modal: alta/baja de emails con guardado automático | released | 2026-08-16 | paulomcnally |
| SPEC-036 | Sección de ayuda/info en configuración SMTP y Voice Monkey (Alexa) | released | 2026-08-16 | paulomcnally |
| SPEC-037 | Secciones colapsables de Email/Voice Monkey y gating de toggles de email | released | 2026-08-16 | paulomcnally |
| SPEC-038 | Limpieza automática de worktrees al liberar una spec | released | 2026-08-16 | paulomcnally |
| SPEC-039 | Dropdowns de UI para horas (generación y check de alertas) con formato AM/PM y 24h | released | 2026-08-16 | p40la-ihost-team |
| SPEC-040 | Analizador de recibos ASSA - Seguro Auto | released | 2026-08-16 | paulomcnally |
| SPEC-041 | Subida múltiple de facturas para importación masiva de pagos | released | 2026-08-16 | paulomcnally |
| SPEC-042 | Fix error NULL en file_hash al escanear facturas con registros existentes en iHost | released | 2026-08-17 | paulomcnally |
| SPEC-043 | Acción Pagar en facturas con fecha de pago, comprobante y referencia | released | 2026-08-31 | p40la-ihost-team |
| SPEC-044 | Menú Pensión Alimenticia en el Sidebar con submenús y páginas en blanco | released | 2026-09-02 | p40la-ihost-team |
| SPEC-045 | CRUD de Hijos en módulo Pensión Alimenticia | released | 2026-09-02 | p40la-ihost-team |
| SPEC-046 | CRUD de Notificaciones en módulo Pensión Alimenticia | released | 2026-09-02 | p40la-ihost-team |
| SPEC-047 | CRUD de Salarios en módulo Pensión Alimenticia | released | 2026-09-02 | p40la-ihost-team |
| SPEC-048 | CRUD de Categorías en módulo Pensión Alimenticia | released | 2026-09-02 | p40la-ihost-team |
| SPEC-049 | Backend de Registros Mensuales de Pensión Alimenticia (support_records, salary_payments, month_closings) | released | 2026-09-02 | p40la-ihost-team |
| SPEC-050 | Página de Registros Mensuales de Pensión Alimenticia (frontend, replicar child-support/records de P4OLA) | released | 2026-09-02 | p40la-ihost-team |
| SPEC-051 | Emails y Generación Mensual de Registros de Pensión Alimenticia | released | 2026-09-02 | p40la-ihost-team |
| SPEC-052 | Fix deprecación Node.js 20 en GitHub Actions del build Docker | released | 2026-09-03 | p40la-ihost-team |
| SPEC-053 | Modo oscuro configurable con default activo | released | 2026-09-03 | p40la-ihost-team |
| SPEC-054 | Módulo Deudas: CRUD con generación automática de cuotas y vista Calendario | released | 2026-09-04 | p40la-ihost-team |
| SPEC-055 | Análisis de Deudas por Mes con Gráficos en la página de Deudas | released | 2026-09-04 | p40la-ihost-team |
| SPEC-056 | Build nativo ARM64 con runner ubuntu-24.04-arm en GitHub Actions | released | 2026-09-04 | p40la-ihost-team |
| SPEC-057 | Fix iconos invisibles en iOS Safari (iPhone) | released | 2026-09-04 | paulomcnally |
| SPEC-058 | Formato de moneda configurable con default Nicaragua (1,000.00) | released | 2026-09-04 | paulomcnally |
| SPEC-059 | Scripts para tareas recurrentes del agente (test-user y check-server) para reducir tokens del prompt | released | 2026-09-04 | p40la-ihost-team |
| SPEC-060 | Fix global de texto de inputs en darkmode en todos los formularios + regla para futuras specs | released | 2026-09-04 | paulomcnally |
| SPEC-061 | Reordenar casas con drag & drop en la página de Casas | released | 2026-09-04 | paulomcnally |
| SPEC-062 | Selector de casas con modal de búsqueda en la página de Servicios | released | 2026-09-04 | paulomcnally |
| SPEC-063 | Flecha atrás en el header para páginas de detalle en lugar del link '← Título' + regla de UI permanente | released | 2026-09-04 | paulomcnally |
| SPEC-064 | Progreso visual de cuotas en detalle de deuda | released | 2026-09-04 | paulomcnally |
| SPEC-065 | Títulos dinámicos en el header según la página cargada | released | 2026-09-04 | paulomcnally |
| SPEC-066 | Aislamiento estricto de sesiones: worktrees obligatorios y main de solo lectura | released | 2026-09-04 | paulomcnally |
| SPEC-067 | Editar seguros de auto (vencidos o no) con menú de 3 puntos en la vista del auto | released | 2026-09-11 | paulomcnally |
| SPEC-068 | Fix zoom móvil global (todas las páginas) | released | 2026-09-11 | p40la-ihost-team |
| SPEC-069 | Webhooks por servicio para facturas | released | 2026-09-11 | paulomcnally |
| SPEC-070 | Historial de cambios de facturas (auditoría) | released | 2026-09-11 | paulomcnally |
| SPEC-071 | Webhook: reactivar facturas soft-deleted en vez de fallar con UNIQUE | released | 2026-09-12 | paulomcnally |
| SPEC-072 | Fix copiar URL de webhook en modal de servicio y quitar API key | released | 2026-09-12 | paulomcnally |
| SPEC-073 | Análisis de facturas por servicio con detección de cambios de monto | released | 2026-09-12 | paulomcnally |
| SPEC-074 | Indicador de tráfico de webhooks en cards de servicios (last_webhook_request) | released | 2026-09-12 | paulomcnally |
| SPEC-075 | Rediseño UX de la página de Configuración (índice + subpáginas) | released | 2026-09-14 | Claude (a pedido de paulomcnally) |
| SPEC-076 | Fix error 500 en GET /api/autos/{id}/available-services (scan 21 vs 23) | released | 2026-09-14 | paulomcnally |
| SPEC-077 | Refactor Responsive de Emails (Mobile) + Paleta de Colores Configurable | released | 2026-09-15 | paulomcnally |
| SPEC-078 | Zona horaria en horarios de envío de alertas | released | 2026-09-16 | paulomcnally |
| SPEC-079 | Bot de Telegram integrado al server (migración Python → Go) | released | 2026-09-16 | p40la-ihost-team |
| SPEC-080 | Bot Telegram: fix matcheo de comandos + registro de comandos (SetMyCommands) | released | 2026-09-16 | p40la-ihost-team |
| SPEC-081 | Fechas de emisión y vencimiento en facturas de servicios y deudas + webhooks | released | 2026-09-19 | paulomcnally |
| SPEC-082 | Bot Telegram: un mensaje por servicio y por deuda + totales por moneda al final | released | 2026-09-19 | paulomcnally |
| SPEC-083 | Bot Telegram: itemizar cuotas pendientes en /deudas_pendientes | released | 2026-09-19 | paulomcnally |
| SPEC-084 | Bot Telegram: itemizar facturas pendientes con fecha de vencimiento | released | 2026-09-19 | paulomcnally |
| SPEC-085 | Bot Telegram: limitar /deudas_pendientes al mes en curso | released | 2026-09-19 | paulomcnally |
| SPEC-086 | Bot Telegram: /deudas_pendientes con el mismo formato de /servicios_pendientes | released | 2026-09-19 | paulomcnally |
| SPEC-087 | Filtro de cuotas en página de deuda | released | 2026-09-19 | opencode |
| SPEC-088 | Alertas automáticas por Telegram (canal push, espejo de los mails) | released | 2026-09-19 | opencode |
| SPEC-089 | Edición de token y chat_ids del bot de Telegram sin borrar la configuración | released | 2026-09-19 | opencode |
| SPEC-090 | Botón de envío manual de alertas desde Configuración → Alertas | released | 2026-09-19 | opencode |
| SPEC-092 | Sincronización manual de servicios con los plugins de p40la-ihost-automation (endpoint + UI + bot) | released | 2026-09-24 | opencode |
| SPEC-091 | Pólizas y ciclos de servicio: ver, agregar y renovar en el detalle | released | 2026-09-24 | opencode |
| SPEC-093 | Sistema de Presupuesto estilo YNAB: grupos/categorías, asignación mensual, recurrencia y transacciones | released | 2026-09-27 | opencode |
| SPEC-094 | Vincular categorías de presupuesto con servicios: transacción automática al pagar facturas | released | 2026-09-27 | opencode |
| SPEC-095 | Reordenar grupos de presupuesto con drag & drop en la vista mensual | released | 2026-09-27 | opencode |
| SPEC-096 | Categorías de presupuesto vinculadas a múltiples servicios + fix dropdown detrás del modal | released | 2026-09-28 | opencode |
| SPEC-097 | Bot Telegram: comando /budget_transaction para registrar transacciones del presupuesto por conversación guiada | released | 2026-09-28 | opencode |
| SPEC-098 | Auto-completar 'Asignado' de una categoría con la suma de la factura más reciente por servicio vinculado | released | 2026-09-28 | opencode |
| SPEC-099 | Transferencias entre cuentas y balance por cuenta en el presupuesto | released | 2026-09-30 | opencode |
| SPEC-100 | Tab Gráfica en Deudas: barras por mes/año de finalización | released | 2026-09-30 | opencode |
| SPEC-101 | Rediseño del tab Gráfica en Deudas: Cronograma y Saldo total (prototipo deudas-grafica.html) | released | 2026-09-30 | opencode |
| SPEC-102 | Responsividad de los gráficos de Deudas: Gráfica, Análisis y Calendario | released | 2026-09-30 | opencode |
| SPEC-103 | Bot Telegram: listado de servicios con plugin de sincronización y botones de sincronizar | released | 2026-10-21 | opencode |
| SPEC-104 | Deudas: separar por pagar del historial, excluir cuotas adelantadas de los totales y finalización automática | released | 2026-10-21 | opencode |
| SPEC-105 | Evolución de deudas en los últimos 12 meses: gráfico comparativo y totales | released | 2026-10-21 | opencode |
| SPEC-106 | Gráfica de deudas: abrir por defecto en Últimos 12 meses y mostrar monto adeudado por mes | released | 2026-10-21 | opencode |
| SPEC-107 | Proyección de finalización de deudas: gráfico escalonado con granularidad mensual o anual | released | 2026-10-21 | opencode |
| SPEC-108 | Evaluación: unificar p40la-ihost-automation dentro de p40la-ihost (una sola app y una sola DB) | released | 2026-10-21 | opencode |
| SPEC-109 | Unificación automation (1/4): migración de esquema y datos a tablas automation_* en app.db | released | 2026-10-21 | opencode |
| SPEC-110 | Unificación automation (2/4): backend integrado (rutas, plugins, scheduler y sync directo) | released | 2026-10-21 | opencode |
| SPEC-111 | Unificación automation (3/4): frontend integrado y selector de cuentas | released | 2026-10-21 | opencode |
| SPEC-112 | Unificación automation (4/4): despliegue único e importación del export JSON | released | 2026-10-21 | opencode |
| SPEC-113 | Estandarización de formato y moneda en todos los montos del módulo de servicios y facturas | released | 2026-10-21 | opencode |
| SPEC-114 | Opción Editar servicio en el menú de acciones del detalle de servicio | released | 2026-10-21 | opencode |
| SPEC-115 | Menú de acciones Editar en el detalle de deuda y estandarización de la etiqueta Editar | released | 2026-10-21 | opencode |
| SPEC-116 | Instituciones: página de vista y formulario con tabs Información y Analizadores | released | 2026-10-21 | opencode |
| SPEC-117 | Menú de acciones (3 puntos) en el detalle del auto con opción Editar | released | 2026-10-21 | opencode |
| SPEC-118 | Autos: campos opcionales y color predefinido | released | 2026-10-21 | opencode |
| SPEC-119 | Importador mensual de gastos escolares y pensión por palabras clave | released | 2026-11-03 | opencode |
| SPEC-120 | Home de Servicios con Análisis, Calendario y Gráfica (espejo de Deudas) | released | 2026-11-03 | opencode |
| SPEC-121 | ASSA: detección de migración del portal Mi ASSANET y CAPTCHA (MVP P0) | released | 2026-11-03 | opencode |
| SPEC-122 | Facturas y comprobantes PDF en pagos de deudas: upload, almacenamiento en volumen y visualización | released | 2026-11-07 | opencode |
| SPEC-123 | Contratos PDF para deudas y servicios: upload, visualización y eliminación | released | 2026-11-07 | opencode |
| SPEC-124 | Autos: mantenimientos por kilometraje e inspecciones mecánicas anuales con PDFs | released | 2026-11-07 | opencode |
| SPEC-125 | Detalle de deuda: resumen humano de tiempo restante, último pago y fin estimado | released | 2026-11-07 | opencode |
| SPEC-126 | Modales del proyecto: confirmación por palabra con Enter y overlay bloqueante sin cierre por click fuera | released | 2026-11-07 | opencode |
| SPEC-127 | Sistema interno de reconocimiento de comprobantes bancarios (nivel proyecto) | released | 2026-11-08 | opencode |
| SPEC-128 | Detalle de deuda: referencia de pago visible y semáforo de puntualidad | released | 2026-11-08 | opencode |
| SPEC-129 | ASSA: sesión asistida por cookie y reuso de parsers SCA (seguimiento de SPEC-121) | released | 2026-11-08 | opencode |
| SPEC-130 | PWA instalable en Android e iOS: HTTPS, manifest, íconos y service worker | released | 2026-11-08 | opencode |
| SPEC-131 | Forma de pago por deuda y plantillas dinámicas de información | released | 2026-11-08 | opencode |
| SPEC-132 | Variables dinámicas en valores por defecto de plantillas de información de deudas | released | 2026-11-09 | opencode |
| SPEC-133 | Módulo de bancos: cuentas y formatos de transferencia (Transferencia y ACH) con plantillas JSON | released | 2026-11-09 | opencode |
| SPEC-134 | Bancos: país desde configuración con selector buscable y acciones en menú de 3 puntos | released | 2026-11-17 | opencode |
| SPEC-135 | Bancos: detalle de cuenta informativo, página de transferencias con tabs y toggles iOS obligatorios | released | 2026-11-17 | opencode |
| SPEC-136 | Skill spec-manager portable: reglas por dominio, bootstrap obligatorio, init y enforcement con hooks | released | 2026-11-17 | opencode |
| SPEC-137 | Tarjetas de crédito, estados de cuenta e importación BAC con módulos namespaced | released | 2026-11-18 | OpenCode |
| SPEC-138 | Formulario de tarjeta: límite en una moneda, fecha de bonificación y semántica de tasas | released | 2026-11-18 | OpenCode |
| SPEC-139 | Estados de cuenta multi-banco: interés bonificable, mora y exceso, conciliación de dos bases e importador BANPRO | released | 2026-11-18 | OpenCode |
| SPEC-140 | Alquiler de viviendas: página de casa, apartado, contratos, cobros en PDF y recordatorios | released | 2026-11-23 | OpenCode |
| SPEC-141 | Hogar: reparaciones y mantenimientos con histórico de insumos y mano de obra | released | 2026-11-23 | OpenCode |
| SPEC-142 | Casas: card sin link Ver y proveedores por línea en reparaciones | released | 2026-11-23 | OpenCode |
| SPEC-143 | Casas: estado de uso y resumen de ingresos y gastos | released | 2026-11-23 | opencode |
| SPEC-144 | Servicios: casa filtrada al crear y alta rápida de institución | released | 2026-11-23 | opencode |
| SPEC-145 | MCP de facturas: servidor de tools y generación/pago masivo por servicio | released | 2026-11-23 | opencode |
| SPEC-146 | MCP de entidades: tools de alta para servicios, instituciones, hogares y bancos | released | 2026-11-23 | opencode |
| SPEC-147 | MCP remoto para Claude: transporte HTTP, OAuth y Tailscale Funnel | released | 2026-11-23 | opencode |
| SPEC-148 | Despliegue del MCP remoto en el iHost con nodo Tailscale dedicado | released | 2026-11-23 | opencode |
| SPEC-149 | UI de API key global del MCP en Configuración | released | 2026-11-23 | opencode |
| SPEC-150 | MCP: búsqueda de entidades por nombre | released | 2026-11-24 | opencode |
| SPEC-151 | MCP de autos: listado, creación/edición y registro de mantenimientos, inspecciones y seguros | released | 2026-11-24 | opencode |
| SPEC-152 | MCP de cuentas bancarias y tarjetas de crédito: alta, búsqueda y edición | released | 2026-11-24 | opencode |
| SPEC-153 | Guardrail de impacto en tools MCP al crear specs y features | released | 2026-11-24 | opencode |
| SPEC-154 | MCP Fase 2: catálogo de tools para funcionalidades web existentes | released | 2026-11-24 | opencode |
| SPEC-155 | MCP: registro de mano de obra e insumos en reparaciones del hogar | released | 2026-11-24 | opencode |
| SPEC-156 | MCP: tool homes_update para editar hogares | released | 2026-11-24 | opencode |
| SPEC-157 | MCP: alta de reparaciones sin líneas y movimiento de insumos/mano de obra entre reparaciones | released | 2026-11-24 | opencode |
| SPEC-158 | Release unificado: app e imagen MCP desde release.sh | released | 2026-11-24 | opencode |
| SPEC-159 | MCP: consulta, edición y borrado de líneas en reparaciones del hogar | released | 2026-11-24 | opencode |
| SPEC-160 | Evitar releases sin cambios en app, MCP y wrapper Tailscale | released | 2026-11-25 | opencode |
| SPEC-162 | Agregar IBAN a cuentas bancarias y tools de gestión | released | 2026-11-25 | opencode |
| SPEC-163 | MCP: consultar categorías del presupuesto y registrar gastos (transacciones) | released | 2026-11-25 | opencode |
| SPEC-164 | Reportes de problemas y mantenimiento en viviendas | released | 2026-11-27 | opencode |
| SPEC-165 | MCP: reportes de problemas y mantenimiento en viviendas (ampliación: evidencia por MCP) | released | 2026-11-27 | opencode |
| SPEC-166 | Registro y módulos de dispositivos por vivienda | released | 2026-11-27 | opencode |
| SPEC-167 | Servicios asociados a casas o vehículos | released | 2026-11-28 | opencode |
| SPEC-168 | Corregir recorte de fotos de casas y autos (fondo negro) | released | 2026-11-29 | Arquitecto de Specs (opencode) |
| SPEC-169 | Ignorar inspecciones mecánicas por año en autos | released | 2026-11-29 | opencode |
| SPEC-170 | Editar un servicio conserva su webhook_uuid y su vínculo de automation | released | 2026-11-29 | opencode |
| SPEC-171 | Mejorar legibilidad de la card de seguros en el detalle de vehículo | released | 2026-11-29 | Arquitecto de Specs (Paperclip) |
| SPEC-172 | Release paralelo sin bloqueos por ramas ajenas y sesiones aisladas | released | 2026-11-29 | opencode |
| SPEC-173 | Ajustar menú contextual de reportes de vivienda | released | 2026-11-29 | Arquitecto de Specs (Paperclip) |
| SPEC-174 | Carrusel de adjuntos y filtros por conversión en reportes de vivienda | released | 2026-11-29 | Arquitecto de Specs (Paperclip) |
| SPEC-175 | Seguros de auto vigentes, cuenta regresiva y registro de combustible | released | 2026-11-29 | opencode |
| SPEC-176 | MCP: registro de gastos desde facturas con referencia de documento y CRUD de transacciones | released | 2026-11-29 | opencode |
| SPEC-177 | MCP: registrar el pago de cuotas de deuda | released | 2026-11-30 | opencode |
| SPEC-178 | MCP: editar la referencia de pago de una cuota de deuda pagada | released | 2026-12-01 | opencode |
| SPEC-179 | MCP: registros de pensión alimenticia, catálogo de tipos de pago y pago | released | 2026-12-02 | opencode |
| SPEC-182 | Finanzas de pensión: dashboard de gastos por categoría, mes e hijo | released | 2026-12-02 | opencode |
| SPEC-180 | Gastos comunes de residencial por casa | released | 2026-12-02 | opencode |
| SPEC-183 | MCP: registro de dispositivos por vivienda | released | 2026-12-03 | opencode |
| SPEC-184 | Buscador de texto en las páginas principales de listados | released | 2026-12-04 | opencode |
| SPEC-185 | Corregir la fecha de pago de cuotas de deuda cargadas en masa | released | 2026-12-08 | opencode |
| SPEC-186 | Menús de acciones (3 puntos) alineados y consistentes en mantenimiento, reportes y dispositivos | released | 2026-12-08 | opencode |
| SPEC-187 | Reclamos en seguros de vehículos y vínculo con reparaciones | released | 2026-12-10 | opencode |
| SPEC-188 | Estados de reclamos (En progreso, Cancelado, Aprobado) en UI y MCP | released | 2026-12-11 | opencode |
| SPEC-189 | Trazabilidad cronológica de reclamos de seguros con evidencia | released | 2026-12-11 | opencode |
| SPEC-191 | Clasificación de vehículos y funciones aplicables por tipo | released | 2026-12-11 | Arquitecto de Specs (Paperclip) |

---

Última actualización del tracker: 2026-12-23 — SPEC-192 released (kilometraje y nivel de combustible por vehículo: columna `autos.fuel_bars` (entero 2..20 nullable) y tabla `auto_mileage_logs` con `mileage`, `recorded_at` y `fuel_level` en barras, FK cascada e índice mediante la migración `0079_auto_mileage_logs`; `fuel_level` de 1 a `fuel_bars` en medias barras, `fuel_percent` derivado y orden no decreciente del kilometraje con `mileage_out_of_order`; invariantes `fuel_bars_below_recorded_level` y `fuel_bars_in_use`; endpoints `GET`/`POST /api/autos/{id}/mileage-logs` y `PUT`/`DELETE /api/autos/{id}/mileage-logs/{log_id}`; 4 tools MCP nuevas `auto_mileage_logs_create/list/update/delete` más `fuel_bars`/`clear_fuel_bars` en `autos_create/update/list` y cascada en `autos_delete`, catálogo 131 → 135 tools (56 lectura + 79 escritura); pestaña Kilometraje con selector de barras accesible, configuración `fuel_bars` en el vehículo, i18n es/en y darkmode; app `v0.5.46` (workflow `51365384188`) multi-arch; MCP `mcp-v0.6.20` (workflow `51365391176`) multi-arch; Tailscale sin cambios; merge `220f1051`; bump `e684095a`; issue #195 cerrado). Release previo: 2026-12-11 — SPEC-191 released (clasificación de vehículos y funciones aplicables por tipo: columna `vehicle_type` en `autos` con enum `car`/`motorcycle`/`bicycle`/`e_scooter`/`other` y migración `0078_add_auto_vehicle_type` (metadata-only, backfill `car`, `CHECK` del enum); matriz de capacidades única en Go (`internal/models/vehicle_type.go`) replicada en el frontend (`frontend/src/constants/vehicleTypes.ts`); validaciones backend que rechazan altas no aplicables con `400 capability_not_applicable` (cargas, inspecciones, pólizas, reclamos y servicios `scope=auto`) y `DELETE /api/autos/{id}` con `409 auto_has_dependencies`; UI condicional en formulario y detalle, listado «Vehículos» con `CreateMenu` y tabs filtradas por capacidad que conservan el historial; tools MCP `autos_create`/`autos_update` con `vehicle_type` y nueva `autos_delete` con `dry_run` por defecto y write gate, catálogo 130 → 131 tools; i18n es/en y darkmode; migración validada sobre copia de producción; app `v0.5.45` (workflow `48884652779`) multi-arch; MCP `mcp-v0.6.19` (workflow `48884656554`) multi-arch; Tailscale sin cambios; merge `10739f30`; bump `624967da`; issue #194 cerrado). Release previo: 2026-12-11 — SPEC-189 released (trazabilidad cronológica de reclamos de seguros con evidencia: tablas `auto_claim_events` y `auto_claim_event_attachments` con migración `0077_auto_claim_events`, FKs `ON DELETE CASCADE`, índice de orden `(claim_id, event_on DESC, id DESC)` y único parcial por `sha256`; endpoints bajo sesión/API key para CRUD de eventos y evidencia —lista, detalle, alta, edición, borrado, multipart, descarga con `Range`/`?download=1` y borrado—; validación por firma real JPEG/PNG/WebP/HEIC/PDF/MP4/QuickTime/WebM, 25 MB por archivo, 20 por evento, dedupe por SHA-256 y escritura atómica en `DATA_DIR/autos/{id}/claims/{claim}/events/{event}`; timeline «Historial» descendente con separadores de mes, chips de intervalo ≥3 días, miniaturas, chips PDF/video, modal de evento con cola de subida y reintento, visor accesible con foco atrapado/Esc y número de reclamo opcional con hint; 8 tools MCP nuevas —`auto_claim_events_list/get/create/update/delete` y `auto_claim_event_attachment_list/add/delete`—, catálogo 122 → 130 tools; migración validada sobre copia de producción; app `v0.5.44` (workflow `48848522068`) multi-arch; MCP `mcp-v0.6.18` (workflow `48848528679`) multi-arch; Tailscale sin cambios; merge `c9d9468b`; bump `cbd7e77a`; issue #192 cerrado). Release previo: 2026-12-11 — SPEC-188 released (estados de reclamos de vehículos: enum `in_progress`/`cancelled`/`approved` con migración `0076_auto_claim_statuses` que reconstruye `auto_claims` y migra `submitted`→`in_progress` y `rejected`→`cancelled`; tool MCP `auto_claims_update` acepta los tres estados y `auto_claims_create` nace en `in_progress`; modal de edición, badge `info`/`success`/`danger`, filtro por estado y chip de días en trámite solo en «En progreso»; i18n es/en y darkmode; app `v0.5.43` (workflow `48832859182`) multi-arch; MCP `mcp-v0.6.17` (workflow `48832867222`) multi-arch; Tailscale sin cambios; merge `f8f0f56c`; bump `e4fc19bb`; issue #191 cerrado). Release previo: 2026-12-10 — SPEC-187 released (reclamos en seguros de vehículos y vínculo con reparaciones: tabla `auto_claims` con migración `0075_auto_claims`, columna nullable `auto_maintenances.claim_id` con FK `ON DELETE SET NULL` e índices; endpoints `GET/POST /api/autos/{id}/claims` y `GET/PUT/DELETE /api/autos/{id}/claims/{claim_id}` bajo sesión/API key con aislamiento por `auto_id`; bloqueos `claim_not_approved`, `claim_has_repairs` y `service_has_claims`; 9 tools MCP nuevas —`auto_claims_list/get/create/update/delete` y `auto_maintenances_list/get/update/delete`— más `claim_id` en `autos_maintenance_register`, catálogo 113 → 122 tools (52 lectura + 70 escritura); sub-pestaña Reclamos en Seguros con alta/edición/detalle, reparaciones vinculadas con totales por moneda, filtros, i18n es/en, darkmode y errores de validación visibles junto al campo; app `v0.5.42` (workflow `48721832917`) multi-arch; MCP `mcp-v0.6.16` (workflow `48721836823`) multi-arch; Tailscale sin cambios; merge `9cca6779`; bump `1a74c3cf`; issue #190 cerrado). Release previo: 2026-12-08 — SPEC-186 released (menús de acciones consistentes en los tabs de vivienda: el alta de Mantenimiento, Reportes, Dispositivos, Alquiler y Gastos comunes usa `CreateMenu`, alineado al borde derecho en todo ancho y con cromo unificado 44×44 (`border-border`, `bg-card`, ícono `text-text-secondary`), filas del panel ≥44 px y a11y `aria-label`/`aria-haspopup`/`aria-expanded`/Escape con retorno de foco; 100 % frontend, sin backend, DB, migraciones, tools MCP ni dependencias nuevas; app `v0.5.41` (workflow `48237019005`) multi-arch; MCP y Tailscale sin cambios; merge `d98dcaa6`; bump `8f161c32`; issue #189 cerrado). Release previo: 2026-12-08 — SPEC-185 released (corrección de la fecha de pago de cuotas de deuda cargadas en masa: endpoint `PUT /api/debt-bills/{id}/paid-at` y tool MCP `debt_bills_payment_date_update` con `dry_run` por defecto, compuerta de escritura, CAS `expected_paid_at` y `days_vs_due`; `paid_at` se guarda como fecha de calendario `YYYY-MM-DD` y el frontend la lee sin corrimiento de zona horaria (`paymentDay`); auditoría `scripts/sql/audit-debt-paid-at.sql`; sin migraciones; catálogo 112 → 113 tools (48 lectura + 65 escritura); app `v0.5.40` (workflow `48099198736`); MCP `mcp-v0.6.15` (workflow `48099204453`); merge `3a4f905f`; bump `dc70f2fc`; corrección de las 36 cuotas ejecutada por MCP (2 sin comprobante quedan sin tocar); issue #188 cerrado). Release previo: 2026-12-04 — SPEC-184 released (buscador de texto local en las 14 páginas raíz de listado: utilidad `filterBySearch`/`foldText` sin dependencias, hook `useListSearch` con `?q=` persistente, componentes `ListSearch` y `SearchNoResults`, composición con filtros y estados existentes, área táctil de limpiar de 44 px, i18n es/en y darkmode; 100 % frontend, sin backend, DB, migraciones, tools MCP ni dependencias nuevas; app `v0.5.39` (workflow `47410686100`) multi-arch; MCP y Tailscale sin cambios; merge `abbdafd6`; bump `6242872e`; issue #187 cerrado). Release previo: 2026-12-03 — SPEC-183 released (MCP: registro de dispositivos por vivienda: 8 tools `home_device_*` sobre el módulo `home.device` de SPEC-166 —`home_device_type_list`, `home_device_list`, `home_device_get`, `home_device_create`, `home_device_update`, `home_device_delete`, `home_device_status` y `home_device_type_create`—, cliente HTTP `internal/mcp/api/home_device.go`, proyección del listado sin `notes`/`host`/`integration_ref`, `dry_run` por defecto y compuerta de escritura, merge parcial con `changed_fields`, archivar/restaurar y `409` con hint; sin migraciones ni cambios de backend/frontend; catálogo 104 → 112 tools (48 lectura + 64 escritura); app `v0.5.38` (workflow `47092167570`, publicada solo por el test de contrato en la allowlist, R-005); MCP `mcp-v0.6.14` (workflow `47092171769`) multi-arch; merge `7860947e`; bump `dbe89573`; issue #186 cerrado). Release previo: 2026-12-02 — SPEC-182 released (Finanzas de pensión: dashboard de gastos por categoría, mes e hijo: página `/pension/finanzas` con KPIs, tendencia de 12 meses, desglose por categoría/hijo y detalle filtrable; endpoint `GET /api/pension/finance/summary` y tool MCP `pension_finance_summary` de solo lectura; agrupación obligatoria por moneda; sin migraciones; catálogo MCP 91 → 92 tools; app `v0.5.37` (workflow `47042307137`); MCP `mcp-v0.6.13` (workflow `47042310578`) multi-arch; merge `8b9c19ab`; bump `899bd253`; issue #185 cerrado). Release previo: 2026-12-02 — SPEC-181 released (buscador y alta rápida de categorías en el dropdown de registros de pensión: los dropdowns de categoría del alta manual y de la edición inline usan `Select` searchable con autofocus; la opción «Agregar» permanece visible al filtrar y abre `AddPensionCategoryModal` para crear la categoría con nombre, reparto 50/100 y moneda vía `POST /api/pension-categories`, dejándola seleccionada sin navegar; sin cambios de backend, esquema, migraciones ni tools MCP; merge `3daa5f13`; sin `release.sh`, bump ni tag por instrucción del usuario; issue #183 cerrado). Release previo: 2026-12-02 — SPEC-180 released (gastos comunes de residencial: entidades `residentials` y `residential_expenses` con migraciones `0072`/`0073`, `homes.residential_id`, `services.residential_id` (P1), tab Gastos comunes en la casa, etiqueta de gasto común en Servicios y breakdown `residential` en finanzas; 12 tools MCP nuevas —`residentials_*`, `residential_expenses_*`, `homes_get` y `homes_delete`—; catálogo 92 → 104 tools (45 lectura + 59 escritura); merge `1a130365`; sin `release.sh` por instrucción del usuario; issue #184 cerrado). Release previo: 2026-12-02 — SPEC-179 released (MCP: registros de pensión alimenticia, catálogo de tipos de pago y pago: seis tools sobre `support_records` —`pension_records_create`, `pension_records_list`, `pension_records_get`, `pension_records_update`, `pension_records_delete` y `pension_records_pay`— con `dry_run` por defecto, compuerta de escritura, `already_paid` idempotente y errores accionables; `pension_catalogs_list` suma `payment_methods`; endpoint nuevo `DELETE /api/pension/records/{id}` limitado a registros `pending` de meses abiertos; catálogo 85 → 91 tools; sin migraciones; app `v0.5.36` (workflow `47006629814`); MCP `mcp-v0.6.12` (workflow `47006632716`) multi-arch; merge `e8a778c0`; bump `0821f1c5`; issue #182 cerrado). Release previo: 2026-12-02 — SPEC-176 released (MCP: registro de gastos desde facturas con referencia de documento y CRUD de transacciones: `document_ref` normalizado en `transactions` con migración `0071_transactions_document_ref` e índice parcial no único, dedup por referencia entre meses, `GET /api/budget/transactions/{id}`, filtro global por `document_ref`, preservación de la referencia en el `PUT` de la UI, tools `budget_transactions_get`/`update`/`delete` con `dry_run` y `confirm`, `suggestions` en `category_not_found`; catálogo 82 → 85 tools; app `v0.5.35` (workflow `46935901699`); MCP `mcp-v0.6.11` (workflow `46935904701`) multi-arch; merge `3019bb28`; bump `ca3e377e`; issue #179 cerrado). Release previo: 2026-12-01 — SPEC-175 released (seguros de auto vigentes, cuenta regresiva y registro de combustible: sub-pestañas Vigentes/Vencidos, chip de cuenta regresiva con semáforo, enlace `tel:` en el número de aseguradora, `fuel_type` en el auto y pestaña Combustible con cargas por gasolinera —categoría `gas_station`—, filtro por año y resumen mensual; migración `0070_auto_fuel_logs`; catálogo 78 → 82 tools; app `v0.5.34` (workflow `46672250146`); MCP `mcp-v0.6.10` (workflow `46672255766`) multi-arch; merge `08bd4a30`; bump `be6e9e78`; issue #178 cerrado). Release previo: 2026-12-01 — SPEC-178 released (MCP: editar la referencia de pago de una cuota de deuda pagada: tool `debt_bills_payment_reference_update` y endpoint `PUT /api/debt-bills/{id}/payment-reference` con `dry_run` por defecto, compuerta de escritura, CAS `expected_reference`, validación de duplicados y desambiguación frente a `debt_bills_pay`/`bills_pay`; catálogo 77 → 78 tools; app `v0.5.33` (workflow `46664252579`); MCP `mcp-v0.6.9` (workflow `46664256536`) multi-arch; merge `d7dd4f1c`; bump `6f78fb19`; issue #181 cerrado). Release previo: 2026-11-30 — SPEC-177 released (MCP: registrar el pago de cuotas de deuda con `debt_bills_pay`: `dry_run` por defecto, compuerta de escritura, validación de pertenencia y fecha, idempotencia `already_paid` y desambiguación frente a `bills_pay`; catálogo 76 → 77 tools; app `v0.5.32` (workflow `46575985268`); MCP `mcp-v0.6.8` (workflow `46575988999`) multi-arch; merge `0ea2321e`; bump `a0bd08a5`; hotfix de robustez en `release.sh` (`2d883b94`); issue #180 cerrado). Release previo: SPEC-174 released (carrusel de adjuntos y filtros por conversión en reportes de vivienda: carrusel accesible sin autoplay con crop 3:2 generado en cliente y preview con fallback, tabs «Sin convertir»/«Convertidas» con contadores y estados vacíos, filtros `converted`/`include` y endpoint `/preview` autenticado; app `v0.5.31` (workflow `46317703591`); merge `f1737e22`; bump `195f0e10`; MCP y Tailscale sin cambios; issue #177 cerrado). Release previo: SPEC-173 released (menú contextual de reportes de vivienda: etiqueta corta «A reparación», filas de 44 px con texto a la izquierda, ancho por contenido con anclaje al lado con espacio y al borde inferior de la tarjeta de título, `cardMenuPosition` testeable y ARIA/Escape; app `v0.5.30` (workflow `46296071837`); merge `8982cc13`; bump `90c8559a`; MCP y Tailscale sin cambios; issue #176 cerrado). Release previo: SPEC-166 released (registro de dispositivos por vivienda: tab, alta con tipo propio desde el dropdown, atributos técnicos, capabilities declaradas, archivado/restauración y detalle de solo lectura; migración `0069_home_devices`; merge `8e4df74b`; sin `release.sh`, bump ni tag por instrucción del usuario; issue #168 cerrado). Release previo: SPEC-171 released (mejorar legibilidad de la card de seguros del detalle de vehículo: card en una columna con encabezado, chips en una línea, monto destacado, filas etiqueta→valor, aviso de destino como bloque y menú de alta junto al encabezado de grupo; tokens de tema y 44 px táctiles; verificación 360/390 px en oscuro/claro y es/en; merge `eea80e5b`; sin bump, tag ni `release.sh` por instrucción del usuario; issue #174 cerrado). Release previo: SPEC-172 released: release paralelo sin bloqueos por ramas ajenas y sesiones aisladas; merge `cc0d6788`; sin cambios de imagen (`release.sh`: «Nada para liberar»); issue #175 cerrado. Release previo: SPEC-170 released: editar un servicio conserva `webhook_uuid` y `automation_account_id`; app `v0.5.28` (workflow `46239631246`); merge `285f3073`; bump `8ff79c21`; issue #173 cerrado; MCP sin cambios. Release previo: SPEC-168 y SPEC-169 con app `v0.5.27` (workflow `46238035264`) y MCP `mcp-v0.6.7` multi-arch (workflow `46238037232`), bump `f0a2d3a5`; issues #171 y #172 cerrados. Contenedores del iHost pendientes de actualización.

2026-12-02 — SPEC-180 released (gastos comunes de residencial: entidades `residentials` y `residential_expenses` con migraciones `0072`/`0073`, `homes.residential_id`, `services.residential_id` (P1), tab Gastos comunes en la casa, etiqueta de gasto común en Servicios y breakdown `residential` en finanzas; 12 tools MCP nuevas —`residentials_*`, `residential_expenses_*`, `homes_get` y `homes_delete`—; catálogo 92 → 104 tools (45 lectura + 59 escritura); merge `1a130365`; sin `release.sh` por instrucción del usuario; issue #184 cerrado).

## 🔄 Flujo de Estados

```
     ┌─────────┐     ┌─────────────────┐     ┌───────────┐     ┌───────────────┐     ┌──────────┐
     │  draft  │────▶│ pending_execution │────▶│ in_progress│────▶│pending_release│────▶│ released │
     └─────────┘     └─────────────────┘     └───────────┘     └───────────────┘     └──────────┘
          │                  │                      │                  │                │
          ▼                  ▼                      ▼                  ▼                ▼
     ┌─────────┐       ┌─────────┐            ┌─────────────┐      ┌───────────┐      ┌──────────┐
     │cancelled│       │cancelled│            │pending_execution│  │in_progress│      │in_progress│
     └─────────┘       └─────────┘            └─────────────┘      └───────────┘      └──────────┘
```

### Leyenda de Estados

| Estado | Emoji | Descripción |
|--------|-------|-------------|
| `draft` | 🟡 | En proceso de redacción/investigación |
| `pending_execution` | 🔵 | Lista para desarrollo, no iniciada |
| `in_progress` | 🟣 | Actualmente en desarrollo |
| `pending_release` | 🟠 | Desarrollo completo, lista para staging/release |
| `released` | 🟢 | Subida a iHost o producción |
| `cancelled` | ⚫ | Cancelada o descartada |

---

## 📝 Cómo usar este sistema

### Crear una nueva spec

Usa la skill `spec-manager`:

```
/spec create "Título de la nueva funcionalidad"
```

O pide al asistente: *"Crear spec para [requerimiento]"*

### Cambiar estado de una spec

```
/spec status SPEC-001 pending_execution
```

O pide al asistente: *"Cambiar SPEC-001 a in_progress"*

### Ver detalle de una spec

```
/spec show SPEC-001
```

---

## 📁 Estructura del directorio

```
docs/specs/
├── README.md              # Este archivo - tracking y contador
├── templates/
│   └── spec-template.md   # Template para nuevas specs
└── SPEC-XXX-*.md         # Archivos de specifications
```

---

2026-11-25 — SPEC-162 released (IBAN en cuentas bancarias: columna 0061, backend/frontend/MCP, búsqueda por IBAN y semántica parcial en `bank_accounts_update`; app `v0.5.22`; MCP `mcp-v0.6.3`; workflows `45760879750`/`45760882804`; issue #164 cerrado). 2026-11-25 — SPEC-163 released (MCP de presupuesto: `budget_categories_list`, `budget_accounts_list`, `budget_transactions_create` con `dry_run`/dedup/`allow_duplicate`/`writes_disabled`, `budget_transactions_list` y `budget_month_view`; catálogo 48 → 53; app `v0.5.22`; MCP `mcp-v0.6.3`; issue #165 cerrado). 2026-11-25 — SPEC-159 released (MCP de reparaciones del hogar: `home_maintenance_get` para el detalle, `home_maintenance_update` e `home_maintenance_item_update` para edición parcial con merge y totales recalculados, y `home_maintenance_item_delete` para borrar una línea sin borrar la cabecera; catálogo 44 → 48 tools (25 lectura + 23 escritura); app `v0.5.21`; MCP `mcp-v0.6.1`; merge `e1abd8d5`; implementación `9e6af4ad`; bump `d26d79cf`; workflows `45559764409`/`45559768235`; sin migraciones ni dependencias nuevas; issue #162 cerrado; pruebas manuales no ejecutadas, release ordenado por el usuario). 2026-11-24 — SPEC-158 released (release unificado: `scripts/release.sh` libera la app y, si hay cambios MCP desde el último `mcp-v*`, crea/pushea `mcp-vX.Y.Z` y verifica la conclusión de ambos workflows; detección por diff en `cmd/mcp-server/`, `internal/mcp/`, `Dockerfile.mcp`, `deploy/mcp/`, workflow, `go.mod` y `go.sum`; se elimina `build-mcp-image.sh`; `--check`/`--no-mcp`; merge `6839e217`; implementación `4bbe1c76`; sin migraciones ni dependencias nuevas; issue #161 cerrado; release de imágenes con `release.sh 0.5.20 0.6.0`; hotfix `2f82203f` del polling de workflows). 2026-11-24 — SPEC-157 released (MCP de reparaciones del hogar: `home_maintenance_create` para el alta sin líneas y `home_maintenance_item_move` para mover mano de obra/insumos entre reparaciones, con destino existente o creado en la misma transacción; endpoint `POST /api/homes/{id}/maintenances/{maintenance_id}/items/move`; catálogo 42 → 44 tools; merge `5d7b0271`; implementación `9274e23e`; integración SPEC-156 `c06167f1`; sin migraciones ni dependencias nuevas; imagen MCP no publicada; issue #160 cerrado; sin pruebas manuales, release ordenado por el usuario). 2026-11-24 — SPEC-156 released (MCP: tool `homes_update` para editar hogares con edición parcial de `name`/`address`/`usage`, validación del enum y rechazo de nombre duplicado; catálogo 41 → 42 tools; contrato, manifiesto y docs actualizados; sin migraciones ni dependencias nuevas; merge `1a5c025d`; implementación `14960d85`; build de Go y frontend verdes; imagen MCP no publicada; issue #159 cerrado). 2026-11-24 — SPEC-155 released (MCP de reparaciones del hogar: tools `home_maintenance_labor_register` y `home_maintenance_supplies_register`; resolución del mantenimiento del día, dedup por línea, `dry_run` y compuerta; `home_maintenance_list` con `date`/`item_type`/`query`/`include_items`; catálogo 39 → 41 tools; merge `0d45c957`; implementación `af63bbc2`; tag/imagen `p40la-mcp:0.5.0` multi-arch; issue #158 cerrado). 2026-11-24 — SPEC-154 released (MCP Fase 2, Ola 1: 19 tools de solo lectura sobre funcionalidades web existentes — `pension_month_summary`, `pension_catalogs_list`, `rental_leases_list`, `rental_lease_get`, `rental_home_status`, `rental_portfolio_summary`, `debt_bills_list`, `credit_card_statements_list`, `credit_card_statements_get`, `home_maintenance_list`, `autos_inspection_alerts`, `bills_by_month`, `bills_summary`, `bills_projection`, `services_get`, `automation_accounts_list`, `automation_runs_list`, `alerts_list`, `settings_status`; contrato `ReadAPI.ReadJSON`; catálogo MCP de 20 → 39 tools; manifiesto y golden actualizados; implementación `6894637c`; sin migraciones ni dependencias nuevas; issue #157 cerrado; hotfix `bbbdd3de`: sobre de `home_maintenance_list`, `webhook_uuid` y `extra_emails`). *Última actualización de este tracker: 2026-11-24 — SPEC-153 released (guardrail de impacto en tools MCP: manifiesto `docs/mcp/tools/impact.json`, analizador `check-mcp-impact.sh`, gate en `pre-commit` y plugin, contratos `tools/list` y backend↔MCP, reglas `ARCH-MCP-TOOLS-MAP`/`DELIV-MCP-IMPACT`/`DELIV-MCP-IMPACT-SUBAGENT`/`TEST-MCP-CONTRACT`; merge de `feature/SPEC-153`; sin cambios de runtime; imagen principal `v0.5.19` publicada (multi-arch); issue #156 cerrado). 2026-11-24 — SPEC-151 released (MCP de autos: tools `autos_list`, `autos_create`, `autos_update`, `autos_maintenance_register`, `autos_inspection_register` y `autos_insurance_register`; fix de `ListAvailableServices`; tests unitarios, protocolo MCP y E2E real; commit `144646f3`; issue #154 cerrado); Última actualización de este tracker: 2026-11-24 — SPEC-152 released (tools MCP de banca: `bank_accounts_search`/`create`/`update` y `credit_cards_search`/`create`/`update`; resolución de banco y moneda, búsqueda con ranking, edición parcial y detección de duplicados; gate `P40LA_MCP_ALLOW_WRITES`; tests unitarios, de protocolo y live con DB sintética; merge `cbf7aab1`; issue #155; sin migraciones, bump ni imagen); 2026-11-24 — Release train SPEC-148 → SPEC-146 → SPEC-150 (imagen `p40la-mcp:0.3.0`): MCP en el iHost con Funnel y OAuth validado, 4 tools de alta y `entities_search`; 8 tools visibles en el conector de claude.ai; dashboard privado. 2026-11-23 — SPEC-149 released (UI de API key global del MCP en Configuración: página `/settings/mcp`, estado, generar/regenerar, copiar una vez, revocar con confirmación, i18n y darkmode; merge `68f7c18f`; bump `7f96ced6`; tag/imagen `v0.5.18`); 2026-11-23 — SPEC-148 en progreso (despliegue del MCP en el iHost con nodo Tailscale dedicado; imágenes `p40la-mcp:0.1.0` y `p40la-mcp-tailscale:0.1.0` publicadas; falta el alta y la validación en el iHost); 2026-11-23 — SPEC-147 released (MCP remoto: modo Streamable HTTP en `/mcp`, OAuth 2.1 de usuario único con DCR/PKCE/refresh rotativo, doble gate de escritura `ALLOW_WRITES`+`REMOTE_WRITES`, auditoría JSONL sin argumentos, rate limit, listener admin separado, `Dockerfile.mcp` multi-arch y runbook de Tailscale Funnel; merge `5ea27291`; bump `cf5f5fa7`; tag/imagen `v0.5.17`; validación local con copia del iHost y Claude Code HTTP; Funnel y conector claude.ai quedan como operación posterior); 2026-11-23 — SPEC-145 released (servidor MCP stdio con tools `bills_list`/`bills_generate`/`bills_pay`; API key global hasheada en `system_settings`; migración `0060_bill_history_source_mcp`; reglas `DELIV-MCP-DOCS`/`DELIV-MCP-DOCS-SUBAGENT` y hook `check-mcp-docs.sh`; validación local contra copia del iHost con 11 facturas pagadas; merge `fd8c83da`; tag/imagen `v0.5.16` multi-arch; deploy al iHost pendiente); 2026-11-23 — SPEC-144 released (servicios: al crear desde un listado filtrado por casa se preselecciona esa casa; dropdown de institución con alta rápida, selección automática y retorno al listado filtrado; sin migraciones; commit `689c0093`; merge `856b713c`; issue #147 cerrado); 2026-11-23 — SPEC-143 released (uso de casa `rental`/`inhabited`/`unused` con estados derivados y colores, filtro por estado con modal, resumen mensual de ingresos/gastos por moneda y tab Finanzas por casa con barras, dona, movimientos y comisión única al inicio; migraciones 0058/0059; commit `085d3f10`; merge `a8a836a4`; issue #146 cerrado); 2026-11-23 — SPEC-142 released (card de casas sin link «Ver», proveedor/contratista por línea en reparaciones con alta rápida de institución desde el dropdown, sin proveedor a nivel de reparación, menús de 3 puntos con «Agregar» y validación de institución en mano de obra; sin migraciones; commit `45eef67d`; merge a `main` `e1a563b9`; issue #145 cerrado); 2026-11-23 — SPEC-141 released (módulo `home.maintenance`: reparaciones del hogar con histórico, insumos y mano de obra con moneda por línea, cantidad/unidad, vínculo a instituciones para compras y totales por moneda; migración 0057; commits `5bb4568f`/`1a470c2d`/`4f10798a`; merge a `main` `cc14ffe5`; issue #144 cerrado); 2026-11-23 — SPEC-140 released (página de casa con alquiler, apartado con vencimiento, contratos con partes, facturación automática por período, PDFs, pagos/recibos, comprobantes, documentos, recordatorios, `PhoneInput`, `NumberInput` y guardrails i18n/números; migraciones 0051–0056; commit `4e6df637`; merge a `main` `6fa789a9`; issue #143 cerrado); 2026-11-18 — SPEC-139 released (estados de cuenta multi-banco: agregados bonificable/mora/atrasos/exceso, conciliación de dos bases, resolver multi-importador con `ErrUnsupportedStatement` y módulo `bank.banpro.ni.creditcard.statement.import`; migración 0050; commit `714429b9`; issue #142 cerrado); 2026-11-18 — SPEC-138 released (límite en una moneda con tipo de cambio y derivación, fecha límite para bonificar, recargo moratorio con total calculado, categoría de tarjeta y `—` para límites no definidos; migración 0049; commit `e2cef500`; issue #141 cerrado); 2026-11-18 — SPEC-137 released (tarjetas de crédito, estados de cuenta, importador BAC y `ARCH-MODULES`; commit `c11958c0` + merge `0358161f`; issue #140 cerrado); 2026-11-17 — SPEC-135 released (detalle de cuenta de solo lectura, página de transferencias con tabs Transferencia/ACH y `?tab=`, acciones en menú de 3 puntos, Toggle iOS obligatorio con guardrail de checkbox nativo, reglas §4.9 y §4.10; commit `4ae981c` + merge `07372e1`; issue #138 cerrado); 2026-11-17 — SPEC-134 released (país de banco con selector buscable ISO 3166-1, setting global `country_code` con default Nicaragua, acciones del detalle en menú de 3 puntos y regla §4.8 de UI; commit `fc0d99e` + merge `0ac489e`; versión 0.6.0; issue #137 cerrado); 2026-11-10 — SPEC-133 released (módulo de bancos: migración 0047, CRUD de bancos/cuentas, formatos Transferencia/ACH en JSON llave/valor, variables bancarias, UI y copia del JSON; commit `35cf462` + merge `5a4514b`; versión 0.5.9; issue #136 cerrado); 2026-11-10 — SPEC-132 released (variables dinámicas en valores por defecto de plantillas de información: catálogo, validación, panel de sugerencias, vista previa y modal de forma de pago en modo lectura/edición; commit `35cf462` + merge `5a4514b`; versión 0.5.9; issue #135 cerrado); 2026-11-08 — SPEC-131 released (forma de pago por deuda, plantillas de información dinámicas, pestaña Información en el modal de pago, migración 0046; commit `d461930` + merge `99b0093`; imagen v0.5.8 multi-arch publicada); 2026-11-08 — SPEC-130 released (PWA instalable Android/iOS: manifest, íconos 192/512/maskable, service worker, rutas/MIME, cookie Secure, card de instalación y Tailscale Serve sobre el nodo `ihost`; merge `e109392`; imagen v0.5.7 multi-arch; contenedor del iHost actualizado; manifest/SW verificados por LAN); 2026-11-08 — SPEC-129 released (ASSA: sesión asistida por cookie, reuso de parsers SCA, plugin v1.2.0 y validación real read-only; imagen v0.5.6); 2026-11-08 — SPEC-121 released (ASSA: MVP P0 de detección de migración del portal Mi ASSANET y CAPTCHA, plugin v1.1.1, mensajes accionables en app/UI; commit 6cb1ebb + merge b5b8bf6; imagen v0.5.5; seguimiento SPEC-129 draft); 2026-11-08 — SPEC-129 draft (ASSA: sesión asistida y parsers del portal MVC nuevo, seguimiento de SPEC-121); 2026-11-08 — SPEC-128 released (referencia de pago visible y semáforo de puntualidad en el detalle de deuda; prueba manual satisfactoria; commits 155847c + e496ba5 + 26bd88c; merge a main); 2026-11-08 — SPEC-127 released (reconocimiento de comprobantes bancarios: nota de débito y confirmación de transferencia, vista previa y asociación confirmada a cuotas pagadas, migración 0045, diferencia pago vs vencimiento; commits 86b2c72 + e3d4b08); 2026-11-08 — SPEC-125 released (resumen humano de tiempo restante, último pago y fin estimado en el detalle de deuda; implementación frontend, tests y validación local; commit ea8ae22); 2026-11-08 — SPEC-124 released (mantenimientos e inspecciones mecánicas en Autos: tabs, página de detalle, líneas de mano de obra e insumos con PDFs, reglas de modales y validación con copia de producción); 2026-11-08 — SPEC-126 released (confirmación por palabra con foco automático y Enter en todos los modales, overlay bloqueante sin cierre por click fuera, escala de capas y cierre visible en todos los estados); 2026-11-07 — SPEC-123 released (contratos PDF de deudas y servicios con upload drag & drop, modal Abrir/Quitar, almacenamiento en `contracts/` y reglas de modales); 2026-11-07 — SPEC-122 released (facturas y comprobantes PDF en pagos de deudas, upload con drag & drop, modal de documento con Abrir/Remover, reglas de modales y validación manual; release Docker v0.5.4 publicado); 2026-11-03 — SPEC-120 released (home de Servicios con tabs Análisis, Calendario, Servicios y Gráfica, estado en querystring y proyección multi-moneda); 2026-11-03 — SPEC-119 released (importador mensual de gastos escolares y pensión con matching por palabras clave, reparto por categoría y validación todo-o-nada); 2026-10-21 — SPEC-118 released (autos con campos opcionales, color predefinido con buscador y guardrail de dropdowns); SPEC-116 released (página de vista y tabs de instituciones); SPEC-117 released (menú Editar en el detalle del auto); SPEC-115 released (menú Editar en el detalle de deuda y estandarización de la etiqueta Editar). 2026-11-27 — SPEC-164 released (reportes de problemas y mantenimiento en viviendas: migración `0062`, módulo `home.workrequest`, evidencia en fotos/video con límites y Range, conversión a reparación reutilizando `home.maintenance`, descarte/reactivación, tab y UI completa; app `v0.5.23`; MCP sin cambios (`mcp-v0.6.3`); merge `de0ac8b1`; implementación `1478734f`; bump `a5d8bd54`; workflow `46099107985`; issue #166 cerrado). 2026-11-27 — SPEC-165 released (MCP de reportes de vivienda: `home_work_request_list`, `home_work_request_get`, `home_work_request_create`, `home_work_request_update`, `home_work_request_convert` y `home_work_request_status`, con `dry_run` y compuerta; catálogo 53 → 59 tools (31 lectura + 28 escritura); app `v0.5.24`; MCP `mcp-v0.6.4` multi-arch; merge `66885698`; implementación `6c4a1625`; bump `336a8324`; workflows `46101201103` y `46101203390`; issue #167 cerrado).*

2026-11-29 — SPEC-167 released (servicios asociados a casas o vehículos, alquileres diarios y finanzas por auto, costo de inspecciones, fotos de autos/casas con recorte, tabs unificados y menús de 3 puntos; app `v0.5.26`; MCP `mcp-v0.6.6`; workflows `46232415652`/`46232418800`; issue #170 cerrado).

2026-11-29 — SPEC-168 released (corrección del recorte de fotos de casas y autos: geometría del rect fuente, guard de límites y 66 tests; merge `9bbfd45e`; issue #171 cerrado). 2026-11-29 — SPEC-169 released (ignorar inspecciones mecánicas por año: migración `0068` con rebuild y CHECK, `result=ignored`, endpoint `POST /api/autos/{id}/inspections/ignored`, tool MCP `auto_inspections_ignore`, modal y detalle; app `v0.5.27`; MCP `mcp-v0.6.7`; workflows `46238035264`/`46238037232`; merge `3e70a830`; bump `f0a2d3a5`; issue #172 cerrado).

2026-11-29 — SPEC-170 released (editar un servicio conserva `webhook_uuid` y su vínculo de automation; merge `285f3073`; app `v0.5.28`; workflow `46239631246`; bump `8ff79c21`; issue #173 cerrado).

2026-11-29 — SPEC-172 released (release paralelo sin bloqueos por ramas ajenas: `release.sh` clasifica ramas como aviso, agrega `--strict-unmerged`, lock `flock` con `RELEASE_LOCK_WAIT` y verificación de ancestría con `origin/main`; Developer/QA usan puerto y PID aislados por spec; merge `cc0d6788`; sin cambios de imagen; issue #175 cerrado).

2026-11-29 — SPEC-171 released (mejorar legibilidad de la card de seguros del detalle de vehículo: card de una columna, filas etiqueta→valor con `<dl>`, chips y badges con tokens, aviso de destino como `role="note"`, encabezado de grupo con el menú de alta y área táctil de 44 px; verificación visual 360/390 px en oscuro/claro y es/en; merge `eea80e5b`; sin bump, tag ni `release.sh` por instrucción del usuario; issue #174 cerrado).
2026-11-29 — SPEC-173 released (ajustar menú contextual de reportes de vivienda: etiqueta corta «A reparación» en una línea, filas de 44 px con texto e ícono a la izquierda, ancho por contenido acotado con anclaje al lado con espacio y al borde inferior de la tarjeta de título, función pura `cardMenuPosition` con tests y mejoras ARIA/Escape; app `v0.5.30`; workflow `46296071837`; merge `8982cc13`; bump `90c8559a`; issue #176 cerrado).

2026-11-29 — SPEC-174 released (carrusel de adjuntos y filtros por conversión en reportes de vivienda: carrusel accesible sin autoplay con crop 3:2 generado en cliente y preview con fallback, tabs «Sin convertir»/«Convertidas» con contadores y estados vacíos, filtros `converted`/`include` y endpoint `/preview` autenticado; app `v0.5.31`; workflow `46317703591`; merge `f1737e22`; bump `195f0e10`; MCP y Tailscale sin cambios; issue #177 cerrado).

2026-12-01 — SPEC-175 released (seguros de auto vigentes, cuenta regresiva y registro de combustible: sub-pestañas Vigentes/Vencidos, chip con semáforo, `tel:`, `fuel_type`, pestaña Combustible con gasolineras `gas_station`, filtro por año y resumen mensual; migración `0070_auto_fuel_logs`; catálogo 78 → 82 tools; app `v0.5.34`; workflow `46672250146`; MCP `mcp-v0.6.10`; workflow `46672255766`; merge `08bd4a30`; bump `be6e9e78`; issue #178 cerrado).
2026-12-01 — SPEC-178 released (MCP: editar la referencia de pago de una cuota de deuda pagada: tool `debt_bills_payment_reference_update` y endpoint `PUT /api/debt-bills/{id}/payment-reference` con `dry_run` por defecto, compuerta de escritura, CAS `expected_reference`, validación de duplicados y desambiguación frente a `debt_bills_pay`/`bills_pay`; catálogo 77 → 78 tools; app `v0.5.33`; workflow `46664252579`; MCP `mcp-v0.6.9`; workflow `46664256536`; merge `d7dd4f1c`; bump `6f78fb19`; issue #181 cerrado).
2026-12-02 — SPEC-176 released (MCP: registro de gastos desde facturas con referencia de documento y CRUD de transacciones: `document_ref` + migración `0071`, dedup por referencia entre meses, `budget_transactions_get`/`update`/`delete`, filtro global y preservación en el `PUT` de la UI; catálogo 82 → 85 tools; app `v0.5.35`; workflow `46935901699`; MCP `mcp-v0.6.11`; workflow `46935904701`; merge `3019bb28`; bump `ca3e377e`; issue #179 cerrado).

2026-12-02 — SPEC-179 released (MCP: registros de pensión alimenticia, catálogo de tipos de pago y pago: tools `pension_records_create`, `pension_records_list`, `pension_records_get`, `pension_records_update`, `pension_records_delete` y `pension_records_pay` con `dry_run` por defecto, compuerta de escritura, `already_paid` idempotente y errores accionables; `pension_catalogs_list` con `payment_methods`; endpoint `DELETE /api/pension/records/{id}` solo para `pending` de meses abiertos; catálogo 85 → 91 tools; sin migraciones; app `v0.5.36`; workflow `47006629814`; MCP `mcp-v0.6.12`; workflow `47006632716`; merge `e8a778c0`; bump `0821f1c5`; issue #182 cerrado).

2026-12-02 — SPEC-182 released (Finanzas de pensión: página `/pension/finanzas` con KPIs, tendencia 12 meses, categorías, hijos y detalle; endpoint `GET /api/pension/finance/summary` y tool `pension_finance_summary`; agrupación por moneda; sin migraciones; catálogo 91 → 92 tools; app `v0.5.37` (workflow `47042307137`); MCP `mcp-v0.6.13` (workflow `47042310578`); merge `8b9c19ab`; bump `899bd253`; issue #185 cerrado).

2026-12-03 — SPEC-183 released (MCP: registro de dispositivos por vivienda: 8 tools `home_device_*`, cliente `internal/mcp/api/home_device.go`, proyección del listado, `dry_run` por defecto con compuerta de escritura, merge parcial con `changed_fields`, archivar/restaurar y `409` con hint; sin migraciones ni cambios de backend/frontend; catálogo 104 → 112 tools; app `v0.5.38` (workflow `47092167570`); MCP `mcp-v0.6.14` (workflow `47092171769`); merge `7860947e`; bump `dbe89573`; issue #186 cerrado).
