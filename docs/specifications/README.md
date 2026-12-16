# JARVIS — Especificaciones

Esta carpeta contiene especificaciones de capacidades del sistema. Los documentos con estado **línea base propuesta** describen comportamiento objetivo y no certifican que la capacidad esté implementada.

## Nuevas capacidades

| Documento | Capacidad | Relación principal |
|---|---|---|
| [JARVIS-DEV v1.0](JARVIS-DEV-v1.0.md) | Ingeniería de software: exploración, diagnóstico, edición aislada, pruebas y Git. | SAD, SRS, API, SEC |
| [JARVIS-PENTEST v1.0](JARVIS-PENTEST-v1.0.md) | Ciberseguridad y pentesting con autorización, scope y Rules of Engagement. | SEC, API, SAD, DEV |
| [JARVIS-LEARN v1.0](JARVIS-LEARN-v1.0.md) | Investigación, experimentación, evaluación y competencias verificadas. | DATA, SAD, SRS, SEC |

## Reglas de integración

1. **SRS:** incorporar los requisitos DEV-*, PENT-* y LEARN-* en una revisión posterior, asignando prioridad y dependencias definitivas.
2. **SAD:** actualizar arquitectura y diagramas solo después de aprobar interfaces, despliegue y límites de autonomía.
3. **API:** definir contratos tipados para tareas, grants, ejecuciones, evidencias y competencias antes de implementar.
4. **SEC:** mantener autorización fuera del LLM, deny-by-default, sandbox, auditoría, límites y aprobación humana.
5. **Estado:** una especificación aprobada no significa que su implementación haya pasado pruebas.

## Documentos rectores

Los documentos SAD, SRS, API, DATA y SEC siguen siendo las referencias transversales. En caso de conflicto, registrar una decisión de arquitectura/cambio y actualizar los documentos afectados de forma coordinada.
