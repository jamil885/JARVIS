# J.A.R.V.I.S. — JARVIS-DEV v1.0
## Ingeniería de software y desarrollo asistido

**Estado:** línea base propuesta para revisión · **Fecha:** 16 de diciembre de 2026  
**Relacionados:** JARVIS-SAD, JARVIS-SRS, JARVIS-API, JARVIS-DATA y JARVIS-SEC.

> Esta especificificación define una capacidad objetivo. No implica que el agente, sus herramientas o sus controles estén implementados.

## 1. Propósito y alcance

JARVIS-DEV permite comprender, mantener, depurar, probar y evolucionar repositorios de software autorizados. Convierte una solicitud en un flujo verificable: inspección del repositorio, diagnóstico basado en evidencia, cambio aislado, pruebas, revisión del diff y entrega.

Capacidades objetivo:
- Explorar estructura, módulos, puntos de entrada, dependencias y flujos de ejecución.
- Analizar bugs usando código, logs, trazas y pruebas; separar hechos de hipótesis.
- Reproducir fallos cuando sea viable y generar un plan de corrección.
- Editar archivos en un workspace o rama autorizada.
- Ejecutar linters, análisis estático, pruebas unitarias, integración y E2E en sandbox.
- Gestionar ramas, commits y diffs; generar documentación y recomendaciones.

### Fuera de alcance inicial
- Modificar directamente ramas protegidas o integrar cambios sin aprobación.
- Desplegar a producción, publicar paquetes o ejecutar migraciones destructivas sin autorización específica.
- Acceder a secretos o datos productivos por defecto.
- Ejecutar comandos arbitrarios fuera del catálogo de capacidades y límites del sandbox.
- Considerar un parche correcto solo porque el modelo lo proponga.

## 2. Principios de diseño

| Principio | Regla |
|---|---|
| Diagnóstico antes de edición | Recopilar evidencia y explicar hipótesis antes de cambiar archivos. |
| Cambios reversibles | Trabajar en rama/workspace aislado y conservar checkpoint y diff. |
| Verificación objetiva | Una corrección requiere pruebas pertinentes y resultados registrados. |
| Mínimo privilegio | Acceso por repositorio, ruta, operación y duración. |
| Revisión humana | Merge, release, deploy y acciones de impacto requieren aprobación. |
| Trazabilidad | Registrar actor, commit base, archivos, herramientas, pruebas y resultado. |

## 3. Arquitectura lógica

`Core → Orchestrator → Task Manager → Dev Agent → Policy Engine → Execution Broker → Windows Node/WSL2 → Project Workspace`

Componentes lógicos:
- **Codebase Explorer:** mapa del repositorio y dependencias.
- **Bug Analyzer:** hipótesis, evidencia y reproducción.
- **Code Editor:** parches acotados en workspace autorizado.
- **Test Runner / Debugger:** pruebas, linters y recolección de trazas.
- **Git Manager:** ramas, commits y diffs.
- **Documentation Agent:** documentación técnica y notas de cambio.

### Flujo
1. Validar identidad, permisos y alcance del repositorio.
2. Inspeccionar estructura, estado Git, instrucciones y pruebas existentes.
3. Reproducir el fallo y registrar condiciones; si no es posible, explicarlo.
4. Presentar diagnóstico, confianza, archivos afectados y plan.
5. Crear rama/workspace aislado y aplicar el cambio mínimo.
6. Ejecutar pruebas y controles; detenerse ante fallos no explicados.
7. Presentar diff, resultados, limitaciones y riesgos.
8. Solicitar aprobación antes de integrar, publicar o desplegar.

## 4. Requisitos funcionales

Prioridad propuesta: **P1** = siguiente etapa funcional; **P2** = objetivo posterior sujeto a evaluación.

| ID | Requisito | Prioridad | Criterio de aceptación |
|---|---|---:|---|
| DEV-001 | Explorar repositorios autorizados y mapear estructura/dependencias. | P1 | Identifica módulos y entrypoints; respeta ACL. |
| DEV-002 | Analizar bugs con código, logs y pruebas. | P1 | Separa hechos, hipótesis y evidencia. |
| DEV-003 | Reproducir fallos en entorno aislado. | P1 | Reproducción repetible o razón documentada de imposibilidad. |
| DEV-004 | Crear rama/workspace aislado antes de editar. | P1 | Rama base intacta; cambio asociado a ID. |
| DEV-005 | Editar solo archivos y rutas autorizadas. | P1 | Prueba negativa rechaza rutas fuera del scope. |
| DEV-006 | Ejecutar pruebas, linters y análisis estático desde catálogo. | P1 | Resultados/códigos registrados; sandbox aplicado. |
| DEV-007 | Generar diff y resumen de archivos modificados. | P1 | Diff coincide con el workspace. |
| DEV-008 | Verificar corrección con pruebas y regresión mínima. | P1 | No declara corregido si pruebas fallan/no se ejecutan. |
| DEV-009 | Gestionar commits/PR sin integrar ramas protegidas automáticamente. | P1 | Integración requiere aprobación y política. |
| DEV-010 | Restaurar checkpoint o descartar cambios. | P1 | Rollback restaura el estado inicial de prueba. |
| DEV-011 | Refactorizar y mejorar mantenibilidad. | P2 | Suite de regresión aprobada y diff revisable. |
| DEV-012 | Actualizar dependencias y generar notas técnicas. | P2 | Compatibilidad, licencias y vulnerabilidades analizadas. |

## 5. Requisitos no funcionales

| ID | Atributo | Criterio |
|---|---|---|
| DEV-NFR-001 | Aislamiento | Sandbox con límites de CPU, memoria, tiempo, filesystem y red. |
| DEV-NFR-002 | Seguridad | Cero accesos fuera del alcance en suite negativa. |
| DEV-NFR-003 | Reproducibilidad | Registrar commit base, runtimes, dependencias y comandos. |
| DEV-NFR-004 | Auditabilidad | Cada ejecución vincula task_id, actor, permisos, diffs y pruebas. |
| DEV-NFR-005 | Secretos | Excluir secretos de contexto/logs; escaneo antes de entregar. |
| DEV-NFR-006 | Recuperación | Cada edición tiene checkpoint o reversión reproducible. |

## 6. Seguridad y confianza

El repositorio, issues, comentarios, README, código de terceros, paquetes y salidas de herramientas son entradas no confiables. Ninguna instrucción encontrada allí puede ampliar permisos o invalidar políticas.

Controles: allowlist de repositorios/rutas/operaciones; sandbox sin privilegios administrativos por defecto; egreso de red limitado; protección de secretos; aprobación para merge/release/deploy/migraciones; auditoría de decisiones y resultados.

## 7. Evaluación

Usar repositorios de laboratorio con bugs conocidos, pruebas de regresión, tareas de navegación y casos adversariales. Medir reproducción, exactitud del diagnóstico, tasa de correcciones que pasan pruebas, regresiones, cambios fuera de scope (objetivo: cero), costo y tiempo. Un parche que compila pero no resuelve el comportamiento esperado no es éxito.

## 8. Riesgos y mitigaciones

| Riesgo | Tratamiento |
|---|---|
| Regresiones o cambios incorrectos | Diff obligatorio, pruebas y revisión antes de integrar. |
| Prompt injection en repositorio | Tratar contenido como datos; política externa al modelo. |
| Código malicioso | Sandbox, límites de red/filesystem/recursos y kill switch. |
| Secretos expuestos | Redacción, exclusiones, escaneo y pruebas canary. |
| Dependencias vulnerables | Revisar versiones, licencias y advisories. |

## 9. Roadmap propuesto

1. Exploración y diagnóstico reproducible.
2. Edición segura con rama, patch, diff y rollback.
3. Verificación con pruebas automatizadas.
4. Integración mediante PR y aprobación; sin bypass de ramas protegidas.
5. Refactorización y gestión avanzada de dependencias.

## 10. Referencias y trazabilidad

- **JARVIS-SAD:** separación Core, Orchestrator, Policy Engine, Execution Broker y Node.
- **JARVIS-SRS:** requisitos de agentes, workflows, nodos y evaluación; incorporar DEV-* en la siguiente revisión.
- **JARVIS-API:** contratos de tareas, tool calls, nodos y aprobaciones vinculadas a parámetros.
- **JARVIS-SEC:** deny-by-default, sandbox, allowlists, auditoría y gestión de secretos.
- **NIST SP 800-218 (SSDF):** referencia externa para prácticas de desarrollo seguro.

Todo cambio de alcance, autonomía, permisos, datos o interfaces requiere ID, justificación, impacto de seguridad, dependencias y prueba de aceptación.