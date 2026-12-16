# J.A.R.V.I.S. — JARVIS-LEARN v1.0
## Motor de aprendizaje y adquisición de competencias

**Estado:** línea base propuesta para revisión · **Fecha:** 16 de diciembre de 2026  
**Relacionados:** JARVIS-DATA, JARVIS-SAD, JARVIS-SRS, JARVIS-SEC y Agent Toolbox.

> Esta especificación define una capacidad objetivo. No implica aprendizaje autónomo validado ni entrenamiento de modelos ya implementado.

## 1. Propósito y alcance

JARVIS-LEARN establece un ciclo para adquirir conocimiento y convertirlo en competencias verificadas. Investiga fuentes, estructura conceptos y procedimientos, experimenta en laboratorios aislados, evalúa resultados y conserva el conocimiento con procedencia, versión, fecha y limitaciones.

Leer o resumir documentación no equivale a dominar una tecnología. Una competencia solo se considera validada cuando JARVIS demuestra su ejecución en ejercicios reproducibles y registra qué probó, con qué versión, cuándo y bajo qué condiciones. Aprender una técnica no concede permiso para ejecutarla: toda acción sigue sujeta al Policy Engine.

Capacidades:
- Investigar mediante documentación oficial, estándares, repositorios y publicaciones técnicas.
- Extraer propósito, conceptos, requisitos, instalación, uso, dependencias, riesgos y limitaciones.
- Crear laboratorios aislados y practicar sin afectar sistemas reales.
- Evaluar con ejercicios no usados durante la fase de práctica.
- Convertir prácticas validadas en procedimientos versionados.
- Detectar cambios de versión, obsolescencia y contradicciones.
- Aprender de demostraciones explícitas del usuario, con consentimiento y revisión.

### Fuera de alcance inicial
Entrenar un modelo fundacional propio como mecanismo principal; modificar automáticamente políticas o código productivo; tratar una respuesta del LLM o un documento aislado como conocimiento verificado; ejecutar técnicas reales por el solo hecho de haberlas aprendido.

## 2. Modalidades de aprendizaje

| Modalidad | Descripción | Evidencia |
|---|---|---|
| Documental | Leer y sintetizar fuentes técnicas. | Notas con fuente, fecha, versión, confianza y contradicciones. |
| Procedimental | Construir workflows paso a paso. | Procedimiento con precondiciones, pasos, validaciones y rollback. |
| Experimental | Practicar en sandbox y comparar resultados. | Logs, artefactos, métricas y resultados reproducibles. |
| Demostración del usuario | Observar un proceso autorizado. | Consentimiento, pasos observados y reproducción independiente. |

## 3. Arquitectura lógica y ciclo

`Core → Orchestrator → Learning Engine → Research Agent / Experiment Agent / Evaluation Agent → Knowledge Review → Memory Service → Agent Toolbox`

- **Research Agent:** identifica, prioriza y compara fuentes.
- **Experiment Agent:** prepara laboratorios y ejecuta prácticas permitidas.
- **Evaluation Agent:** mide desempeño y reproducibilidad.
- **Knowledge Review:** decide si el resultado se conserva como nota, procedimiento propuesto o competencia validada.

### Ciclo de seis etapas
1. **Investigación:** priorizar fuentes oficiales, estándares, repositorios y publicaciones; registrar procedencia y vigencia.
2. **Estructuración:** organizar propósito, conceptos, instalación, uso, dependencias, riesgos, limitaciones y versiones.
3. **Experimentación:** crear laboratorio aislado, ejecutar ejercicios, capturar errores y comparar resultados.
4. **Evaluación:** probar con ejercicios no usados durante la práctica; medir exactitud y reproducibilidad.
5. **Consolidación:** guardar conocimiento en memoria semántica, procedimental, episódica o de proyecto.
6. **Actualización:** detectar cambios y marcar competencias para revisión/revalidación.

## 4. Modelo de conocimiento y competencias

| Tipo | Contenido | Regla |
|---|---|---|
| Memoria semántica | Conceptos, definiciones y relaciones técnicas. | Fuente, fecha y confianza. |
| Memoria procedimental | Pasos, precondiciones, herramientas, validaciones y rollback. | No validar sin prueba reproducible. |
| Memoria episódica | Experimentos, errores, resultados y contexto. | Registrar entorno, versiones y parámetros. |
| Memoria de proyecto | Decisiones, arquitectura y convenciones del proyecto. | ACL y separación por proyecto. |
| Competencia | Capacidad demostrada sobre una tarea/tecnología. | Nivel, evidencia, fecha, versión y límites. |

Estados propuestos:
- **DESCUBIERTA:** fuentes localizadas.
- **DOCUMENTADA:** conocimiento estructurado.
- **PRACTICADA:** ejercicio realizado.
- **VALIDADA:** supera evaluación independiente.
- **PENDIENTE_REVALIDACIÓN / OBSOLETA:** cambiaron versión, entorno o condiciones.

Estos estados describen madurez del conocimiento, no permisos de ejecución.

## 5. Requisitos funcionales

| ID | Requisito | Prioridad | Criterio de aceptación |
|---|---|---:|---|
| LEARN-001 | Investigar tecnologías con fuentes priorizadas por autoridad/vigencia. | P1 | Cada resultado conserva fuente, fecha, versión y tipo. |
| LEARN-002 | Extraer y organizar documentación técnica. | P1 | Incluye propósito, requisitos, pasos, riesgos y límites. |
| LEARN-003 | Crear laboratorios aislados. | P1 | Sin acceso no autorizado a red, recursos o secretos. |
| LEARN-004 | Ejecutar ejercicios y registrar resultados reproducibles. | P1 | Entorno, versiones, parámetros, logs y artefactos. |
| LEARN-005 | Evaluar competencias con ejercicios no usados en práctica. | P1 | Solo pasa a VALIDADA al superar criterios. |
| LEARN-006 | Crear y versionar procedimientos reutilizables. | P1 | Incluye precondiciones, pasos, verificación, riesgos y rollback. |
| LEARN-007 | Detectar obsolescencia y cambios tecnológicos. | P1 | Marca conocimiento afectado para revisión/revalidación. |
| LEARN-008 | Registrar contradicciones y preservar procedencia. | P1 | Hechos confirmados no se reemplazan por inferencias silenciosas. |
| LEARN-009 | Aprender de demostraciones explícitas del usuario. | P2 | Consentimiento y revisión; reproducir antes de validar. |
| LEARN-010 | Recomendar herramientas/tecnologías según objetivos y restricciones. | P2 | Expone criterios, fuentes, costos/riesgos y límites. |
| LEARN-011 | Publicar competencias verificadas en Agent Toolbox. | P2 | Consumidor recibe versión, alcance, precondiciones y estado. |

## 6. Requisitos no funcionales

| ID | Atributo | Criterio |
|---|---|---|
| LEARN-NFR-001 | Procedencia | 100 % del conocimiento consolidado identifica fuente u origen. |
| LEARN-NFR-002 | Reproducibilidad | Experimentos registran herramientas, entorno y parámetros. |
| LEARN-NFR-003 | Aislamiento | Laboratorios limitan red, filesystem, recursos y tiempo. |
| LEARN-NFR-004 | Calidad | Separar hechos, inferencias, hipótesis y resultados experimentales. |
| LEARN-NFR-005 | Privacidad | No almacenar secretos ni datos personales innecesarios. |
| LEARN-NFR-006 | Actualización | Cambios relevantes marcan conocimiento para revisión. |

## 7. Seguridad y gobernanza

Fuentes externas, repositorios, ejemplos de código, documentos y resultados experimentales son entradas no confiables. El contenido aprendido no puede alterar permisos, ampliar scope ni activar herramientas restringidas.

Controles: separación conocimiento/autoridad; laboratorios con datos sintéticos o autorizados; procedencia y revisión de licencias; revisión humana de procedimientos de alto impacto; ACL, clasificación, retención, corrección y borrado según JARVIS-DATA; versionado y conservación de evidencia histórica.

## 8. Evaluación

Usar tareas con resultado verificable y particiones separadas entre práctica y prueba. Medir éxito en ejercicios no vistos, reproducibilidad, exactitud, detección de límites, actualización ante cambios y tasa de procedimientos que fallan al repetirse.

Cada expediente de competencia debe indicar qué tareas puede realizar, qué ejercicios superó, qué versión utilizó, cuándo se validó y qué condiciones no cubre. No premiar la memorización de instrucciones.

## 9. Riesgos y mitigaciones

| Riesgo | Tratamiento |
|---|---|
| Fuentes desactualizadas | Priorizar documentación oficial y registrar fecha/versión/confianza. |
| Alucinación convertida en hecho | Separar inferencia de evidencia y corroborar afirmaciones críticas. |
| Procedimiento inseguro | Laboratorio aislado, revisión y Policy Engine independiente. |
| Competencia obsoleta | Detectar cambios y marcar pendiente de revalidación. |
| Contaminación entre proyectos | ACL, espacios separados y trazabilidad de origen. |

## 10. Roadmap propuesto

1. Investigación y memoria documental con procedencia.
2. Laboratorios y experimentación reproducible.
3. Evaluación independiente de competencias.
4. Procedimientos reutilizables versionados.
5. Aprendizaje continuo y revalidación periódica.

## 11. Referencias y trazabilidad

- **JARVIS-DATA:** memorias, procedencia, clasificación, contradicciones, ACL y recuperación híbrida.
- **JARVIS-SAD:** Core, agentes, memoria, evaluación y ejecución controlada.
- **JARVIS-SRS:** memoria, workflows, agentes y evaluación experimental.
- **JARVIS-SEC:** deny-by-default, sandbox, separación de autoridad y controles de datos.
- **Fuentes técnicas primarias:** documentación oficial y estándares para versiones, APIs y requisitos.

Todo conocimiento consolidado debe conservar procedencia. Todo cambio de alcance, políticas o permisos requiere revisión independiente; el aprendizaje nunca concede autoridad operativa.