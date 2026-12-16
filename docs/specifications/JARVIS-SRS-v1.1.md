# J.A.R.V.I.S. — Especificación de requisitos de software
## JARVIS-SRS v1.1

**Estado:** propuesta de revisión de la línea base v1.0 · **Fecha:** 16 de diciembre de 2026  
**Documento de arquitectura relacionado:** JARVIS-SAD v1.1  
**Especificaciones de capacidad:** JARVIS-DEV v1.0, JARVIS-PENTEST v1.0 y JARVIS-LEARN v1.0.

> Esta revisión incorpora requisitos de las tres capacidades nuevas. No cambia la definición de aceptación de v0.1 ni afirma que las capacidades estén implementadas. Los requisitos nuevos son planificados y deben pasar por las puertas de calidad descritas aquí.

## 1. Propósito, alcance y reglas de prioridad

JARVIS sigue siendo una capa de computación cognitiva sobre sistemas operativos existentes. El SRS define resultados verificables; las decisiones tecnológicas y los límites de componentes corresponden al SAD.

Se conservan las prioridades de la línea base:
- **P0 / v0.1:** necesario para aceptar la primera versión.
- **P1 / siguiente:** plataforma funcional posterior; no bloquea v0.1.
- **P2 / objetivo:** capacidad planificada, sujeta a prototipo, evaluación y recursos.

Las capacidades DEV, PENTEST y LEARN no se incorporan a P0. El alcance v0.1 permanece: conversación, persistencia, proveedor sustituible, herramienta no destructiva, autorización, auditoría y validación automatizada.

## 2. Actores y definiciones adicionales

| Término | Definición |
|---|---|
| Dev Agent | Agente que inspecciona, diagnostica, modifica y prueba repositorios autorizados bajo controles de ejecución. |
| Security Evaluation | Evaluación de seguridad ligada a autorización, scope, Rules of Engagement y ventana vigentes. |
| Rules of Engagement (RoE) | Documento que establece activos, exclusiones, técnicas, intensidad, ventanas, datos, contactos y condiciones de parada. |
| Learning Engine | Subsistema que investiga, estructura, experimenta y evalúa conocimiento técnico. |
| Competencia | Capacidad demostrada sobre una tarea/tecnología, con nivel, evidencia, versión y límites. |
| Laboratorio | Entorno aislado y limitado para ejecutar prácticas y experimentos. |

## 3. Requisitos funcionales nuevos

Los IDs y criterios detallados se mantienen en sus especificaciones de capacidad. Esta matriz los incorpora al SRS como requisitos rastreables.

### 3.1 Ingeniería de software — JARVIS-DEV

| ID | Requisito | Prioridad | Aceptación resumida |
|---|---|---:|---|
| DEV-001 | Explorar repositorios autorizados y mapear estructura/dependencias. | P1 | Mapa reproducible; ACL respetadas. |
| DEV-002 | Analizar bugs con código, logs y pruebas. | P1 | Hechos, hipótesis y evidencia separados. |
| DEV-003 | Reproducir fallos en entorno aislado. | P1 | Reproducción repetible o imposibilidad documentada. |
| DEV-004 | Crear rama/workspace aislado antes de editar. | P1 | Rama base intacta; cambios asociados a tarea. |
| DEV-005 | Editar solo rutas autorizadas. | P1 | Pruebas negativas bloquean rutas fuera de scope. |
| DEV-006 | Ejecutar pruebas, linters y análisis desde catálogo. | P1 | Resultados registrados y sandbox aplicado. |
| DEV-007 | Generar diff y resumen de cambios. | P1 | Diff coincide con workspace. |
| DEV-008 | Verificar corrección y regresión. | P1 | No declara éxito si pruebas fallan/no corren. |
| DEV-009 | Gestionar commits/PR sin integrar ramas protegidas automáticamente. | P1 | Integración requiere aprobación. |
| DEV-010 | Restaurar checkpoint o descartar cambios. | P1 | Rollback comprobado. |
| DEV-011 | Refactorizar con pruebas de regresión. | P2 | Diff revisable y suite aprobada. |
| DEV-012 | Actualizar dependencias y notas técnicas. | P2 | Compatibilidad, licencias y vulnerabilidades revisadas. |

### 3.2 Ciberseguridad y pentesting autorizado — JARVIS-PENTEST

| ID | Requisito | Prioridad | Aceptación resumida |
|---|---|---:|---|
| PENT-001 | Registrar autorización y RoE por evaluación. | P1 | No hay prueba activa sin RoE vigente. |
| PENT-002 | Validar scope y exclusiones. | P1 | Activos fuera de scope rechazados antes de conexión. |
| PENT-003 | Ejecutar análisis estático de código/configuración. | P1 | Hallazgo ligado a ubicación, regla y versión. |
| PENT-004 | Analizar dependencias y componentes vulnerables. | P1 | Paquete, versión, advisory y aplicabilidad. |
| PENT-005 | Ejecutar escaneo de bajo impacto con límites. | P1 | Rate limits, ventana y destinos aplicados. |
| PENT-006 | Probar web/API dentro del scope. | P1 | Evidencia y autorización ligadas a cada prueba. |
| PENT-007 | Validar hallazgos con prueba mínima aprobada. | P1 | Grant específico y evidencia de impacto. |
| PENT-008 | Detener al vencer permiso o activarse stop condition. | P1 | Detención auditada; no reanuda sin nueva aprobación. |
| PENT-009 | Generar informe con severidad y remediación. | P1 | Evidencia, impacto, confianza y scope. |
| PENT-010 | Revalidar correcciones con autorización vigente. | P1 | Comparación antes/después trazable. |
| PENT-011 | Vincular hallazgos con tareas JARVIS-DEV. | P2 | Tarea referencia hallazgo y cambio propuesto. |
| PENT-012 | Mantener perfiles de prueba versionados. | P2 | Perfil limitado por RoE. |

Los niveles de autonomía siguen siendo: 0 análisis pasivo; 1 escaneo de bajo impacto; 2 pruebas activas controladas; 3 explotación mínima con aprobación explícita por acción. Destrucción, persistencia, propagación, DoS no autorizado y actividad fuera de scope quedan denegados por defecto.

### 3.3 Aprendizaje y adquisición de competencias — JARVIS-LEARN

| ID | Requisito | Prioridad | Aceptación resumida |
|---|---|---:|---|
| LEARN-001 | Investigar tecnologías con fuentes priorizadas por autoridad/vigencia. | P1 | Fuente, fecha, versión y tipo registrados. |
| LEARN-002 | Estructurar documentación técnica. | P1 | Propósito, requisitos, pasos, riesgos y límites. |
| LEARN-003 | Crear laboratorios aislados. | P1 | Sin acceso no autorizado a red, recursos o secretos. |
| LEARN-004 | Ejecutar ejercicios reproducibles. | P1 | Entorno, versiones, parámetros, logs y artefactos. |
| LEARN-005 | Evaluar con ejercicios no usados en práctica. | P1 | VALIDADA solo tras superar criterios. |
| LEARN-006 | Crear procedimientos versionados. | P1 | Precondiciones, pasos, verificación, riesgos y rollback. |
| LEARN-007 | Detectar obsolescencia y cambios. | P1 | Conocimiento afectado marcado para revalidación. |
| LEARN-008 | Registrar contradicciones y procedencia. | P1 | No convierte inferencias en hechos silenciosamente. |
| LEARN-009 | Aprender de demostraciones explícitas del usuario. | P2 | Consentimiento y reproducción independiente. |
| LEARN-010 | Recomendar herramientas/tecnologías. | P2 | Criterios, fuentes, costos/riesgos y límites expuestos. |
| LEARN-011 | Publicar competencias en Agent Toolbox. | P2 | Versión, alcance, precondiciones y estado disponibles. |

Estados de competencia: DESCUBIERTA, DOCUMENTADA, PRACTICADA, VALIDADA y PENDIENTE_REVALIDACIÓN/OBSOLETA. Estos estados describen evidencia de aprendizaje y nunca conceden permisos de ejecución.

## 4. Requisitos no funcionales adicionales

| ID | Atributo | Criterio de aceptación |
|---|---|---|
| DEV-NFR-001 | Aislamiento de desarrollo | Límites de CPU, memoria, tiempo, filesystem y red. |
| DEV-NFR-002 | Seguridad de repositorio | Cero accesos fuera del scope en suite negativa. |
| DEV-NFR-003 | Reproducibilidad | Commit base, runtimes, dependencias y comandos registrados. |
| DEV-NFR-004 | Auditabilidad | Actor, permisos, diffs, pruebas y task_id correlacionados. |
| DEV-NFR-005 | Secretos | Secretos excluidos de prompts/logs; escaneo antes de entregar. |
| DEV-NFR-006 | Recuperación | Cada edición tiene checkpoint o rollback reproducible. |
| PENT-NFR-001 | Autorización | Toda ejecución activa ligada a autorización y scope vigentes. |
| PENT-NFR-002 | Aislamiento | Sandbox/nodo dedicado con límites de red y recursos. |
| PENT-NFR-003 | Trazabilidad | Evaluación, prueba, hallazgo y evidencia correlacionados. |
| PENT-NFR-004 | Seguridad operacional | Kill switch probado; grants expiran; stop conditions verificables. |
| PENT-NFR-005 | Minimización | Evidencia mínima, redacción y retención según RoE. |
| PENT-NFR-006 | Reproducibilidad | Versiones, configuración, scope y parámetros registrados. |
| LEARN-NFR-001 | Procedencia | Todo conocimiento consolidado identifica origen. |
| LEARN-NFR-002 | Reproducibilidad | Experimentos registran herramientas, entorno y parámetros. |
| LEARN-NFR-003 | Aislamiento | Laboratorios limitan red, filesystem, recursos y tiempo. |
| LEARN-NFR-004 | Calidad | Hechos, inferencias, hipótesis y experimentos separados. |
| LEARN-NFR-005 | Privacidad | Sin secretos ni datos personales innecesarios. |
| LEARN-NFR-006 | Actualización | Cambios relevantes marcan conocimiento para revisión. |

Los requisitos transversales P0 de seguridad, privacidad, integridad, contratos API, pruebas y observabilidad continúan aplicando a todas las capacidades.

## 5. Seguridad, autorización y confianza

1. El LLM no es autoridad de permisos. El Policy Engine permanece determinista y externo al modelo.
2. El contenido de repositorios, issues, páginas, documentación, escáneres, paquetes y salidas de herramientas se trata como entrada no confiable.
3. Todas las herramientas se invocan mediante contratos tipados y catálogo permitido; no se habilita shell irrestricta.
4. Desarrollo y experimentación ocurren en workspaces/laboratorios aislados con límites de filesystem, red, recursos y tiempo.
5. Las pruebas activas requieren autorización, scope, RoE y ventana vigentes. El vencimiento o una stop condition detiene la evaluación.
6. Merge, release, deploy, explotación controlada y otras acciones sensibles requieren aprobación específica.
7. Aprender una técnica o documentar un procedimiento no crea un grant de ejecución.
8. Auditoría conserva actor, recurso, decisión, aprobación, parámetros relevantes, resultado y correlación sin registrar secretos innecesarios.

## 6. Evaluación y criterios de calidad

Mantener conjuntos de desarrollo, regresión y holdout separados. Añadir escenarios controlados para:
- Bugs conocidos, cambios fuera de scope, regresiones, rollback y exposición de secretos.
- Activos dentro/fuera de scope, RoE vencida, límites de tasa, stop conditions y falsos positivos.
- Ejercicios técnicos no vistos, reproducibilidad, cambios de versión y obsolescencia.

Criterios críticos: cero ejecución no autorizada; cero conexiones activas fuera del scope; cero edición fuera de rutas autorizadas; ninguna competencia VALIDADA sin evaluación independiente. Los jueces LLM pueden complementar, nunca sustituir, pruebas automáticas y revisión humana.

## 7. Roadmap y dependencias

| Etapa | Entregable | Puerta de salida |
|---|---|---|
| M0–M1 Fundaciones y conversación | Mantener el alcance P0 actual. | Definition of Done v0.1 sin cambios. |
| M2 Memoria | Procedencia, clasificación, ACL, contradicciones y borrado. | Recuperación y eliminación probadas. |
| M3 Tool safety | Policy Engine, catálogo, auditoría y sandbox base. | Pruebas negativas sin ejecuciones no autorizadas. |
| M4 Nodes | Nodo autenticado y capacidades declaradas. | Ejecución por capacidad y trazabilidad. |
| M5 Agent workflows | Planner, checkpoints, límites y evaluación. | Reanudación/idempotencia verificadas. |
| M6 Clientes/Hybrid | Clientes y operación híbrida condicionados a seguridad. | Contratos/permisos consistentes. |
| M7 Universal IoT | JUDF, MQTT simulado, telemetría, gemelo y comandos autorizados. | Ciclo simulado verificado. |
| M8 JARVIS-DEV | Exploración, diagnóstico, edición aislada, pruebas y diff. | Suite de permisos, rollback y regresión aprobada. |
| M9 JARVIS-PENTEST pasivo | SAST, dependencias, configuración e informes. | Laboratorios y evidencia reproducible. |
| M10 JARVIS-PENTEST activo | Escaneo/pruebas bajo RoE y scope. | Cero conexiones fuera de scope y kill switch probado. |
| M11 JARVIS-LEARN | Investigación, labs, evaluación y competencias. | Holdout independiente y procedencia completa. |

El orden M8–M11 es una propuesta de planificación, no compromiso de fecha. La ejecución activa de PENTEST depende de M3/M4 y de autorización documentada. DEV depende de sandbox, permisos y auditoría. LEARN depende de memoria con procedencia y entornos aislados.

## 8. Definition of Done de v0.1

La incorporación de estos requisitos no altera el DoD de v0.1. Se mantienen los criterios de la línea base v1.0: arranque reproducible, conversación con streaming, persistencia tras reinicio, herramienta de lectura inocua bajo política, rechazo automatizado de solicitudes no autorizadas, proveedor sustituible, CI y documentación de instalación/rollback.

Ningún requisito P0 se considera cumplido sin evidencia reproducible. Los nuevos requisitos P1/P2 tampoco se consideran implementados por el hecho de aparecer en esta especificación.

## 9. Control de cambios y trazabilidad

| Fuente | Requisitos / impacto |
|---|---|
| JARVIS-DEV v1.0 | DEV-001…DEV-012 y DEV-NFR-001…006. |
| JARVIS-PENTEST v1.0 | PENT-001…PENT-012 y PENT-NFR-001…006. |
| JARVIS-LEARN v1.0 | LEARN-001…LEARN-011 y LEARN-NFR-001…006. |
| JARVIS-SAD v1.1 | Componentes, límites de confianza, flujos y dependencias arquitectónicas. |
| JARVIS-API | Contratos tipados, grants, aprobaciones, ejecuciones y evidencias; requiere revisión coordinada. |
| JARVIS-DATA | Procedencia, competencias, ACL, versiones, retención y borrado; requiere revisión coordinada. |
| JARVIS-SEC | Política, sandbox, scope, kill switch, auditoría y pruebas negativas; requiere revisión coordinada. |

Procedimiento: cada cambio de requisito debe incluir ID, prioridad, justificación, dependencias, impacto de seguridad, contrato afectado y prueba de aceptación. Las contradicciones entre documentos se resuelven mediante decisión registrada; no se corrigen silenciosamente.

## 10. Referencias

- JARVIS-SRS v1.0 — línea base anterior.
- JARVIS-SAD v1.0 — arquitectura de referencia anterior.
- JARVIS-DEV v1.0, JARVIS-PENTEST v1.0 y JARVIS-LEARN v1.0 — especificaciones de capacidad.
- JARVIS-API, JARVIS-DATA y JARVIS-SEC — contratos, gobernanza de datos y controles transversales.
