# JARVIS — Especificaciones

Esta carpeta contiene especificaciones de capacidades y documentos rectores. Los documentos con estado **propuesta de revisión** o **línea base propuesta** describen comportamiento objetivo; no certifican que una capacidad esté implementada.

## Documentos rectores

| Documento | Función |
|---|---|
| [JARVIS-SRS v1.1](JARVIS-SRS-v1.1.md) | Requisitos verificables, prioridades, aceptación y roadmap ampliado. |
| [JARVIS-SAD v1.1](JARVIS-SAD-v1.1.md) | Arquitectura lógica ampliada, flujos, límites de confianza y dependencias. |

## Especificaciones de capacidad

| Documento | Capacidad | Relación principal |
|---|---|---|
| [JARVIS-DEV v1.0](JARVIS-DEV-v1.0.md) | Ingeniería de software: exploración, diagnóstico, edición aislada, pruebas y Git. | SAD, SRS, API, SEC |
| [JARVIS-PENTEST v1.0](JARVIS-PENTEST-v1.0.md) | Ciberseguridad y pentesting con autorización, scope y Rules of Engagement. | SEC, API, SAD, DEV |
| [JARVIS-LEARN v1.0](JARVIS-LEARN-v1.0.md) | Investigación, experimentación, evaluación y competencias verificadas. | DATA, SAD, SRS, SEC |

## Reglas de integración

1. **SRS/SAD:** las revisiones v1.1 incorporan las tres capacidades como requisitos/arquitectura planificados, sin alterar el DoD P0 de v0.1.
2. **API:** definir contratos tipados para workspace scope, evaluación/RoE, grants, aprobaciones, ejecuciones, evidencias y competencias antes de implementar.
3. **DATA:** formalizar procedencia, competencias, ACL, versiones, retención y borrado en el modelo de datos.
4. **SEC:** mantener autorización fuera del LLM, deny-by-default, sandbox, auditoría, scope, kill switch y aprobación humana.
5. **Estado:** una especificación aprobada no significa que su implementación haya pasado pruebas.

En caso de conflicto entre documentos, registrar una decisión de arquitectura/cambio y actualizar las referencias afectadas de forma coordinada.
