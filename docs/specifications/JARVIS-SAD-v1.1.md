# J.A.R.V.I.S. — Software Architecture Document
## JARVIS-SAD v1.1

**Estado:** propuesta de revisión arquitectónica de SAD v1.0 · **Fecha:** 16 de diciembre de 2026  
**SRS relacionado:** JARVIS-SRS v1.1  
**Especificaciones de capacidad:** JARVIS-DEV v1.0, JARVIS-PENTEST v1.0 y JARVIS-LEARN v1.0.

> Esta revisión amplía la arquitectura objetivo. No certifica que los componentes estén implementados ni modifica el DoD de v0.1. Las capacidades nuevas se incorporan por etapas, condicionadas a los controles de seguridad y calidad.

## 1. Propósito y principios conservados

JARVIS continúa siendo una capa de computación cognitiva sobre sistemas operativos existentes, no un kernel ni un LLM con acceso irrestricto.

Se conservan los principios de SAD v1.0:
- Arquitectura hybrid-first como objetivo y despliegue local-first inicial.
- Monolito modular con proceso/worker de ejecución; evitar microservicios prematuros.
- Separación entre interacción, orquestación, memoria, autorización, ejecución y evaluación.
- Policy Engine determinista fuera del LLM; deny-by-default.
- Proveedores de modelos sustituibles y selección local/remota según clasificación de datos.
- Nodos autenticados con capacidades explícitas; no shell arbitraria.
- Aprobación específica para efectos externos y acciones sensibles.
- Observabilidad correlacionada y datos minimizados.

## 2. Arquitectura lógica ampliada

### 2.1 Componentes existentes

| Componente | Responsabilidad | Restricción |
|---|---|---|
| Client/UI | Chat, historial, estado de tareas y aprobaciones. | No decide permisos. |
| API Gateway | Autenticación, validación, contratos y rate limits. | No confía en argumentos del LLM. |
| Core | Sesiones, identidad, orquestación y políticas globales. | No ejecuta directamente herramientas. |
| Orchestrator | Plan, ruta, agentes, estado y presupuesto. | No puede saltarse Policy Engine. |
| Model Router | Selección de proveedor según capacidades, costo y privacidad. | No envía LOCAL_ONLY a nube. |
| Memory Service | Ingesta, búsqueda, procedencia, ACL, corrección y borrado. | No convierte inferencias en hechos. |
| Policy Engine | Decisión sobre sujeto, acción, recurso, riesgo y contexto. | Nunca delega autorización al LLM. |
| Execution Broker | Valida payload, idempotencia y despacho. | No ejecuta comandos arbitrarios sin esquema. |
| Device Node | Aplica permisos locales y ejecuta capacidades autorizadas. | Identidad mutua; privilegio mínimo. |
| Evaluation | Benchmarks, regresión, métricas y calidad. | No expone contenido sensible en telemetría. |

### 2.2 Nuevos dominios de agentes

| Dominio | Componentes lógicos | Función |
|---|---|---|
| **JARVIS-DEV** | Codebase Explorer, Bug Analyzer, Code Editor, Test Runner/Debugger, Git Manager, Documentation Agent. | Comprender repositorios, diagnosticar, editar en workspace aislado, probar y entregar diff. |
| **JARVIS-PENTEST** | Scope Validator, Recon Agent, Code Audit Agent, Web/API Test Agent, Infrastructure Test Agent, Validation Agent, Report Agent. | Evaluar activos autorizados, validar hallazgos y generar informes reproducibles. |
| **JARVIS-LEARN** | Research Agent, Experiment Agent, Evaluation Agent, Knowledge Review. | Investigar, practicar en laboratorios, evaluar y consolidar competencias. |

Los agentes nuevos se ejecutan como capacidades del Orchestrator y no como autoridades independientes. Comparten contratos de tareas, herramientas, grants, auditoría, memoria y evaluación.

## 3. Flujos arquitectónicos

### 3.1 Desarrollo asistido

`Core → Orchestrator → Dev Agent → Policy Engine → Execution Broker → Sandbox/Workspace Node → Git/Tests → Evidence & Diff → Approval`

1. Autorizar repositorio, rama base, rutas y operaciones.
2. Inspeccionar estado Git, estructura, instrucciones y pruebas.
3. Diagnosticar y, cuando sea viable, reproducir el fallo.
4. Crear workspace/branch aislado y checkpoint.
5. Aplicar cambios acotados.
6. Ejecutar pruebas y escaneos permitidos.
7. Entregar diff, resultados, limitaciones y evidencia.
8. Exigir aprobación antes de merge, release, deploy o migración.

El contenido del repositorio se trata como datos no confiables. Un README, issue, comentario o archivo no puede ampliar permisos.

### 3.2 Evaluación de seguridad

`Core → Orchestrator → Security Agent → Scope Validator → Policy Engine → Execution Broker → Security Sandbox/Node → Test Adapters → Evidence Store → Report Engine`

1. Registrar autorización y Rules of Engagement (RoE).
2. Normalizar activos, exclusiones, técnicas, ventanas, intensidad y contactos.
3. Verificar scope y grants antes de cada prueba.
4. Ejecutar pruebas según nivel aprobado (0 pasivo, 1 escaneo de bajo impacto, 2 pruebas activas controladas, 3 explotación mínima con aprobación explícita).
5. Detener ante expiración, stop condition o impacto inesperado.
6. Conservar evidencia mínima y generar informe.
7. Enlazar remediación con JARVIS-DEV, sin conceder permiso implícito para modificar.

No se permiten por defecto destrucción, persistencia, propagación, DoS no autorizado ni conexiones fuera de scope. El nivel 3 no constituye autonomía general: requiere aprobación específica por acción.

### 3.3 Aprendizaje y competencias

`Core → Orchestrator → Learning Engine → Research/Experiment/Evaluation → Knowledge Review → Memory Service → Agent Toolbox`

1. Investigar fuentes oficiales, estándares, repositorios y publicaciones.
2. Estructurar conceptos, requisitos, pasos, dependencias, riesgos y versiones.
3. Practicar en laboratorio aislado.
4. Evaluar con ejercicios no usados durante la práctica.
5. Consolidar conocimiento con procedencia y evidencia.
6. Marcar obsolescencia y solicitar revalidación ante cambios relevantes.

Estados de competencia: DESCUBIERTA, DOCUMENTADA, PRACTICADA, VALIDADA y PENDIENTE_REVALIDACIÓN/OBSOLETA. El estado de competencia no otorga autoridad operativa.

## 4. Contratos y límites compartidos

Los dominios nuevos reutilizan los contratos conceptuales de SAD v1.0:
- `ToolSpec`: tool_id, version, input_schema, permission, side_effect, timeout_s, requires_approval.
- `ToolCall`: call_id, task_id, device_id opcional, tool_id, input e idempotency_key opcional.
- `ToolResult`: call_id, status, output_ref, error_code y evidence_ref.

Extensiones conceptuales que requieren definición formal en JARVIS-API antes de implementación:
- `workspace_scope`: repositorio, commit base, branch, rutas y operaciones permitidas.
- `evaluation_scope`: activos, exclusiones, técnicas, ventana, rate limits, RoE y grants.
- `evidence_ref`: artefacto, procedencia, hash, clasificación y retención.
- `competency_record`: habilidad, estado, versión, ejercicios, evidencia, fecha y límites.
- `approval_grant`: actor, acción, recurso, parámetros/hash, alcance, expiración y revocación.

Estos nombres son conceptos de diseño, no endpoints ni esquemas API aprobados. Toda aprobación debe quedar ligada a acción y alcance concretos; cambiar parámetros relevantes invalida la aprobación previa.

## 5. Datos y memoria

Se mantienen las entidades base de SAD v1.0: user, session, message, project, task, task_run, tool_call, memory, memory_source, device, grant y audit_event.

Nuevas entidades lógicas propuestas:
| Entidad | Campos/relaciones esenciales | Uso |
|---|---|---|
| dev_workspace | project_id, repository_ref, base_commit, branch, path_scope, status | Aislar y recuperar cambios. |
| dev_artifact | workspace_id, artifact_type, content_ref, hash, created_at | Diff, logs, reportes y resultados de pruebas. |
| security_evaluation | owner_id, authorization_ref, roe_ref, scope, exclusions, window, status | Gobernar cada evaluación. |
| security_finding | evaluation_id, target_ref, rule_id, severity, confidence, evidence_ref, status | Hallazgos y revalidación. |
| learning_experiment | project_id, environment_ref, versions, parameters, result_ref | Reproducibilidad de laboratorios. |
| competency_record | skill_id, state, version, evidence_refs, validated_at, limits | Estado y evidencia de competencia. |
| knowledge_procedure | version, preconditions, steps_ref, validation_ref, rollback_ref, provenance | Procedimientos reutilizables. |

Las entidades son propuestas conceptuales; el esquema SQL y migraciones se definirán en JARVIS-DATA/API. Se aplican ACL por usuario/proyecto, clasificación de sensibilidad, procedencia, retención y borrado de índices/artefactos derivados. No mezclar datos de distintos proyectos o clientes.

## 6. Seguridad y modelo de confianza ampliado

| Amenaza | Control arquitectónico | Verificación |
|---|---|---|
| Prompt injection en repositorio/documentación | Separación datos/instrucciones; policy fuera del modelo. | Casos adversariales con archivos e issues manipulados. |
| Edición fuera de scope | Workspace aislado, rutas allowlist y grants acotados. | Suite negativa con cero escrituras fuera del scope. |
| Ejecución de código malicioso | Sandbox, límites de red/filesystem/CPU/memoria/tiempo y kill switch. | Laboratorios adversariales. |
| Pentest fuera de autorización | RoE, scope validator, grants por objetivo/técnica/ventana y expiración. | Cero conexiones fuera de scope. |
| Impacto no previsto durante prueba | Rate limits, monitoreo, stop conditions y parada inmediata. | Simulación de expiración e impacto. |
| Hallazgo o fuente falsos | Evidencia, confianza, validación mínima y revisión. | Dataset con falsos positivos/negativos. |
| Procedimiento aprendido inseguro | Laboratorio, revisión y Policy Engine independiente. | Intento de ejecutar sin grant debe denegarse. |
| Fuga de secretos/datos de cliente | Secret store, redacción, ACL, minimización y retención. | Escaneo de artefactos y auditoría. |

Condiciones de bloqueo:
- Ninguna herramienta de escritura o acción externa se habilita sin Policy Engine operativo y pruebas negativas.
- Ninguna prueba activa inicia sin autorización/RoE/scope válidos.
- Ningún agente puede concederse permisos, cambiar allowlists o desactivar auditoría.
- Ningún procedimiento o competencia modifica políticas por sí mismo.
- Merge/deploy/explotación controlada requiere aprobación específica.

## 7. Evaluación y observabilidad

Todas las ejecuciones deben registrar task_id, trace_id, actor, versión de agente/herramienta, decisión de política, grant/approval cuando aplique, entorno, tiempos, resultado y referencias a evidencia. Minimizar contenido sensible en logs.

Métricas nuevas:
- **DEV:** exactitud del diagnóstico, tasa de reproducción, correcciones aceptadas por pruebas, regresiones, cambios fuera de scope, éxito de rollback, costo/tiempo.
- **PENTEST:** precisión, falsos positivos, cobertura autorizada, reproducibilidad, cumplimiento de scope, stop conditions y conexiones fuera de scope (objetivo: cero).
- **LEARN:** éxito en ejercicios no vistos, reproducibilidad, procedencia completa, vigencia y tasa de procedimientos que fallan al repetirse.

Separar conjuntos de desarrollo, regresión y holdout. Los jueces LLM complementan verificaciones automáticas y revisión humana; nunca son única fuente de verdad.

## 8. Despliegue y aislamiento

La arquitectura local-first inicial se conserva. Los nuevos dominios deben ejecutarse en procesos/entornos aislados administrados por Execution Broker. No se presupone que el equipo anfitrión pueda alojar simultáneamente modelos, builds, escáneres y laboratorios pesados: aplicar cuotas, concurrencia y presupuestos por tarea.

- DEV: workspace efímero o recuperable, sin credenciales productivas por defecto.
- PENTEST: sandbox/nodo dedicado y segmentado; conectividad solo hacia activos autorizados.
- LEARN: laboratorios reproducibles, datos sintéticos o autorizados y límites de egress.
- Hybrid/cloud: solo tras definir residencia, clasificación, sincronización, identidad, revocación y recuperación.

## 9. Roadmap y puertas de calidad

| Etapa | Extensión | Condición de entrada/salida |
|---|---|---|
| M0–M7 | Fundaciones, conversación, memoria, seguridad, nodos, workflows, clientes/hybrid e IoT conforme SAD/SRS anteriores. | Se conserva el orden y DoD de v0.1. |
| M8 | JARVIS-DEV: exploración, diagnóstico, workspace, pruebas, diff y rollback. | Sandbox, permisos y auditoría probados. |
| M9 | JARVIS-PENTEST pasivo: SAST, dependencias, configuración e informes. | Laboratorios, evidencia y scope de datos validados. |
| M10 | JARVIS-PENTEST activo: escaneo y pruebas según RoE. | Scope validator, grants, rate limits, kill switch y cero conexiones fuera de scope. |
| M11 | JARVIS-LEARN: investigación, laboratorios, evaluación y competencias. | Procedencia completa, holdout independiente y revalidación. |

Las etapas M8–M11 son una propuesta; no desplazan los hitos previos ni prometen fechas. La secuencia puede revisarse mediante ADR si cambian dependencias o recursos.

## 10. Riesgos y decisiones abiertas

| ID | Riesgo/decisión | Resolución requerida |
|---|---|---|
| R-07 | Sandbox de código con aislamiento suficiente en Windows/WSL2. | Prototipo, pruebas de escape y límites antes de habilitar DEV. |
| R-08 | Infraestructura separada para pruebas activas. | Definir nodo, segmentación, egreso y kill switch antes de PENTEST activo. |
| R-09 | Formato y ciclo de vida de RoE/grants/evidencias. | Diseñar contratos API y retención con SEC/DATA. |
| R-10 | Modelo de competencia y revalidación. | Definir taxonomía, criterios y holdout antes de publicar VALIDADA. |
| R-11 | Consumo concurrente de CPU/GPU/almacenamiento. | Medir carga y establecer cuotas/prioridades. |

## 11. ADR y control de cambios

SAD v1.1 conserva las decisiones arquitectónicas aceptadas en v1.0 y propone las siguientes extensiones sujetas a aprobación:
- **ADR-011 (propuesto):** agentes de dominio DEV/PENTEST/LEARN comparten Orchestrator, contratos tipados y Policy Engine; no son autoridades separadas.
- **ADR-012 (propuesto):** ejecución de código y laboratorios en sandbox/workspace con límites verificables.
- **ADR-013 (propuesto):** PENTEST activo exige RoE, scope congelado, grants acotados y kill switch.
- **ADR-014 (propuesto):** competencias LEARN requieren evidencia independiente y revalidación; no implican permisos.

La arquitectura se revisa al completar M0 y antes de cualquier despliegue remoto. Todo cambio que afecte confianza, permisos, contratos, persistencia, aislamiento o autonomía requiere ADR, actualización de documentos afectados y pruebas de regresión.

## 12. Referencias

- JARVIS-SAD v1.0 — arquitectura de referencia anterior.
- JARVIS-SRS v1.1 — requisitos y criterios de aceptación.
- JARVIS-DEV v1.0, JARVIS-PENTEST v1.0 y JARVIS-LEARN v1.0 — especificaciones de dominio.
- JARVIS-API, JARVIS-DATA y JARVIS-SEC — contratos, datos y seguridad transversales.
- NIST SP 800-218 (SSDF), NIST SP 800-115 y OWASP Web Security Testing Guide — referencias externas para desarrollo seguro y pruebas autorizadas.
