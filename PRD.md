# PRD - Developer Tool Directory

## 1. Resumen

Developer Tool Directory es un directorio curado de herramientas para desarrolladores. Su objetivo es ayudar a descubrir, comparar y evaluar herramientas tecnicas sin depender de listas dispersas, recomendaciones poco estructuradas o multiples pestanas abiertas.

El producto combina una experiencia frontend estatica, rapida y optimizada para SEO con una API en Go y PostgreSQL para soportar busqueda, submissions publicas y futuras funciones administrativas.

## 2. Vision del producto

Crear un indice profesional de herramientas para desarrolladores con experiencia similar a un marketplace informativo: denso, escaneable, confiable y orientado a decisiones tecnicas.

El producto debe priorizar:

- Descubrimiento rapido de herramientas.
- Fichas tecnicas utiles para evaluar opciones.
- Comparaciones claras entre alternativas.
- Paginas indexables para herramientas, categorias y comparaciones.
- Flujo publico para sugerir nuevas herramientas.
- Arquitectura simple, escalable y facil de mantener.

## 3. Problema

Los desarrolladores suelen evaluar herramientas saltando entre sitios oficiales, GitHub, documentacion, blogs, posts sociales y recomendaciones informales. Esto genera friccion, comparaciones incompletas y perdida de tiempo.

El directorio resuelve este problema centralizando informacion clave: categoria, descripcion, pricing, plataformas, stack, tags, links oficiales, casos de uso, pros, contras, alternativas y herramientas similares.

## 4. Objetivos

- Permitir que un usuario encuentre rapidamente herramientas relevantes por categoria, stack, pricing, plataforma o busqueda.
- Ofrecer paginas de detalle suficientemente completas para tomar una decision inicial.
- Crear una base SEO fuerte para captar busquedas long-tail de herramientas, categorias y comparaciones.
- Habilitar sugerencias publicas de nuevas herramientas para alimentar el catalogo.
- Preparar el producto para una fase posterior con panel admin, aprobacion editorial y datos dinamicos.

## 5. No objetivos iniciales

- No construir una red social ni sistema de reviews completo en el MVP.
- No implementar pagos, afiliados o monetizacion en la primera fase.
- No crear cuentas de usuario funcionales como requisito del directorio principal.
- No depender de JavaScript pesado para la experiencia principal.
- No reemplazar documentacion oficial de cada herramienta.

## 6. Usuarios objetivo

### Desarrollador individual

Busca herramientas para resolver problemas puntuales: testing, deploy, analytics, API clients, bases de datos o frameworks frontend.

Necesita:

- Encontrar opciones rapido.
- Entender casos de uso.
- Ver links oficiales, GitHub y docs.
- Comparar alternativas antes de probar.

### Tech lead o fundador tecnico

Evalua herramientas para un stack de producto o MVP.

Necesita:

- Comparar pricing, madurez, plataforma y open source.
- Revisar pros, contras y alternativas.
- Crear una shortlist de opciones confiables.

### Maintainer o vendor de herramienta

Quiere sugerir su herramienta para aparecer en el directorio.

Necesita:

- Un formulario simple.
- Criterios claros de inclusion.
- Estado editorial futuro para aprobacion o rechazo.

## 7. Estado actual del proyecto

### Frontend

Stack:

- Astro
- TypeScript
- Tailwind CSS
- Componentes Astro reutilizables
- Datos locales en `src/data`

Pantallas existentes:

- Home con buscador, herramientas destacadas, categorias, nuevas entradas y colecciones.
- Catalogo `/tools` con buscador, filtros visuales y ordenamiento visual.
- Detalle `/tools/[slug]` con ficha tecnica, links, tags, casos de uso, pros, contras, screenshots, similares y alternativas.
- Categorias `/categories` y `/categories/[slug]`.
- Colecciones `/collections`.
- Comparacion `/compare`.
- Envio de herramienta `/submit`.
- Login, registro y dashboard visual como superficies preparatorias.

### Backend

Stack:

- Go
- Chi
- pgx
- PostgreSQL
- OpenAPI
- Docker Compose

Endpoints previstos o implementados en contrato:

- `GET /health`
- `GET /api/tools`
- `GET /api/tools/:slug`
- `GET /api/categories`
- `GET /api/categories/:slug/tools`
- `GET /api/tags`
- `GET /api/search?q=`
- `POST /api/submissions`

Modelo de datos:

- `tools`
- `categories`
- `tags`
- `tool_tags`
- `submissions`
- `collections`
- `collection_tools`

## 8. Requisitos funcionales

### 8.1 Home

La home debe funcionar como primera pantalla util del directorio.

Debe incluir:

- Busqueda principal.
- Conteo o senales de catalogo.
- Herramientas destacadas.
- Categorias principales.
- Herramientas recientes.
- Colecciones curadas.

Criterios de aceptacion:

- El usuario puede entender el proposito del producto en menos de 5 segundos.
- El buscador esta visible en la primera pantalla.
- Hay caminos claros hacia catalogo, categorias, colecciones y submission.

### 8.2 Catalogo de herramientas

El catalogo debe permitir explorar todas las herramientas publicadas.

Debe incluir:

- Grid de cards.
- Busqueda.
- Filtros por categoria.
- Filtros por pricing.
- Filtros por plataforma.
- Filtros por stack o tags.
- Orden por popularidad, reciente, open source o destacado.

Criterios de aceptacion:

- Cada card muestra nombre, descripcion corta, categoria, pricing, plataformas y tags clave.
- Los filtros reducen resultados de forma predecible.
- El estado vacio comunica que no hay resultados y ofrece una accion clara.

### 8.3 Detalle de herramienta

Cada herramienta debe tener una pagina indexable y compartible.

Debe incluir:

- Nombre.
- Descripcion corta.
- Descripcion larga.
- Links a sitio oficial, GitHub, docs y changelog cuando existan.
- Categoria.
- Pricing.
- Plataformas.
- Tags y stack.
- Estado open source.
- Casos de uso.
- Pros y contras.
- Alternativas.
- Herramientas similares.
- Metadata SEO y Open Graph.

Criterios de aceptacion:

- La pagina resuelve la pregunta "para que sirve y cuando deberia considerarla".
- Los links externos son visibles y accionables.
- Las herramientas relacionadas pertenecen a la misma categoria o comparten intencion.

### 8.4 Categorias

Las categorias deben organizar el catalogo por area de trabajo.

Categorias iniciales:

- Frontend
- API
- DevOps
- Database
- Analytics
- Testing

Criterios de aceptacion:

- Cada categoria tiene descripcion breve orientada a SEO.
- Cada pagina de categoria lista herramientas relacionadas.
- La navegacion entre categoria y detalle es clara.

### 8.5 Colecciones

Las colecciones deben agrupar herramientas por flujo de trabajo o intencion.

Colecciones iniciales:

- Frontend essentials
- DevOps toolkit
- Open source gems

Criterios de aceptacion:

- Cada coleccion tiene nombre, descripcion y lista de herramientas.
- El usuario puede abrir cada herramienta desde la coleccion.

### 8.6 Comparaciones

El producto debe preparar paginas tipo `A vs B`.

Debe incluir:

- Tabla comparativa.
- Diferencias por pricing, plataforma, categoria, open source y casos de uso.
- Recomendacion por escenario.
- Links a paginas de detalle.

Criterios de aceptacion:

- La tabla permite comparar opciones sin abrir varias paginas.
- Cada comparacion puede convertirse en pagina SEO individual en fases futuras.

### 8.7 Submission publica

El usuario debe poder sugerir herramientas para revision.

Campos:

- Nombre.
- URL oficial.
- GitHub.
- Docs.
- Categoria sugerida.
- Pricing.
- Descripcion.
- Tags sugeridos.

Criterios de aceptacion:

- El formulario valida campos obligatorios.
- El envio crea una submission con estado `pending`.
- La respuesta comunica exito o error.

### 8.8 API publica

La API debe exponer datos publicados para frontend, integraciones y busqueda.

Requisitos:

- Listar herramientas publicadas.
- Consultar herramienta por slug.
- Listar categorias.
- Listar herramientas por categoria.
- Listar tags.
- Buscar herramientas por texto.
- Crear submissions publicas.

Criterios de aceptacion:

- Los endpoints devuelven JSON consistente.
- Los errores usan formato `{ "error": "mensaje" }`.
- Los filtros publicos no devuelven herramientas en estado `draft` o `archived`.

### 8.9 Admin futuro

El panel admin no es requisito funcional del MVP publico, pero la arquitectura debe soportarlo.

Capacidades previstas:

- Crear herramientas.
- Editar herramientas.
- Archivar herramientas.
- Revisar submissions.
- Aprobar submissions y convertirlas en herramientas.
- Rechazar submissions.
- Gestionar categorias y tags.

## 9. Requisitos no funcionales

### Performance

- El frontend debe priorizar salida estatica y bajo JavaScript.
- Las paginas principales deben cargar rapidamente en conexiones medias.
- Las imagenes y screenshots deben estar optimizadas.

### SEO

- Cada herramienta debe tener titulo y descripcion unicos.
- Las categorias deben tener contenido introductorio indexable.
- Las comparaciones deben estar preparadas para URLs especificas.
- El sitio debe generar sitemap y metadata social en fases posteriores.

### Accesibilidad

- Los controles deben tener labels o nombres accesibles.
- La navegacion debe funcionar con teclado.
- Los colores deben mantener contraste adecuado.
- Los estados vacios, errores y validaciones deben ser legibles.

### Mantenibilidad

- Los componentes Astro deben permanecer reutilizables.
- Los datos locales deben seguir un esquema tipado.
- La API debe mantener OpenAPI actualizado.
- Las migraciones de base de datos deben ser versionadas.

### Seguridad

- La API debe validar inputs de submissions.
- El backend no debe exponer datos administrativos sin autenticacion.
- Las URLs recibidas en submissions deben validarse antes de publicarse.

## 10. Modelo de datos funcional

### Tool

Representa una herramienta publicada o candidata.

Campos clave:

- `id`
- `name`
- `slug`
- `shortDescription`
- `longDescription`
- `websiteUrl`
- `githubUrl`
- `docsUrl`
- `logoUrl`
- `pricingType`
- `platform`
- `isOpenSource`
- `status`
- `category`
- `tags`
- `createdAt`
- `updatedAt`

### Category

Agrupa herramientas por area.

Campos clave:

- `id`
- `name`
- `slug`
- `description`
- `createdAt`
- `updatedAt`

### Tag

Permite busqueda y filtrado transversal.

Campos clave:

- `id`
- `name`
- `slug`
- `createdAt`
- `updatedAt`

### Submission

Representa una herramienta sugerida por usuarios.

Campos clave:

- `id`
- `name`
- `websiteUrl`
- `description`
- `githubUrl`
- `docsUrl`
- `pricingType`
- `suggestedCategory`
- `suggestedTags`
- `status`
- `createdAt`
- `updatedAt`

## 11. Roadmap recomendado

### Fase 1 - Directorio estatico

- Consolidar home, catalogo, categorias, colecciones y detalle.
- Mejorar filtros del catalogo en cliente o build time.
- Completar metadata SEO por pagina.
- Agregar sitemap.

### Fase 2 - API y datos reales

- Completar conexion entre frontend y API.
- Usar PostgreSQL como fuente de verdad.
- Conectar `POST /api/submissions` con el formulario.
- Crear exportador JSON para builds estaticos si se mantiene arquitectura SSG.

### Fase 3 - Busqueda y comparacion

- Mejorar busqueda por texto, tags, categoria, pricing y plataforma.
- Crear paginas comparativas individuales.
- Agregar recomendaciones por caso de uso.

### Fase 4 - Admin editorial

- Construir panel de revision de submissions.
- Aprobar, rechazar y editar herramientas.
- Gestionar categorias, tags y colecciones.

### Fase 5 - Personalizacion opcional

- Guardar herramientas favoritas.
- Crear shortlists.
- Historial de comparaciones.
- Cuentas de usuario si el valor esta validado.

## 12. Metricas de exito

### Producto

- Porcentaje de usuarios que usan busqueda o filtros.
- Click-through a sitios oficiales, GitHub o docs.
- Visitas a paginas de detalle por sesion.
- Uso de paginas de categoria y colecciones.
- Numero de submissions recibidas.

### SEO

- Paginas indexadas.
- Impresiones por herramienta, categoria y comparacion.
- CTR organico.
- Keywords long-tail capturadas.

### Calidad del catalogo

- Herramientas publicadas por categoria.
- Tiempo promedio de revision de submissions.
- Porcentaje de submissions aprobadas.
- Cobertura de campos completos por herramienta.

## 13. Riesgos y mitigaciones

| Riesgo | Impacto | Mitigacion |
| --- | --- | --- |
| Catalogo pequeno al inicio | Menor valor percibido | Priorizar calidad, colecciones y categorias con contenido claro |
| Datos desactualizados | Perdida de confianza | Agregar proceso editorial y fechas de revision |
| Filtros solo visuales en MVP | Experiencia incompleta | Implementar filtrado real como prioridad inmediata |
| Submission spam | Ruido operativo | Validacion, rate limiting y moderation queue |
| SEO thin content | Bajo rendimiento organico | Enriquecer paginas con casos de uso, alternativas y comparaciones |

## 14. Preguntas abiertas

- El producto se mantendra como directorio editorial o aceptara reviews de comunidad?
- Habra monetizacion por afiliados, sponsorships o listings destacados?
- Las comparaciones seran generadas editorialmente o automaticamente desde datos estructurados?
- El frontend consumira la API en runtime o seguira usando exportacion estatica desde PostgreSQL?
- Las cuentas de usuario son necesarias para guardar herramientas o se posponen indefinidamente?

## 15. Definicion de MVP

El MVP esta completo cuando:

- La home permite buscar y explorar herramientas.
- El catalogo muestra herramientas con filtros funcionales.
- Cada herramienta tiene pagina de detalle indexable.
- Las categorias y colecciones muestran herramientas relacionadas.
- El formulario de submission crea registros en backend.
- La API publica responde con datos desde PostgreSQL.
- El proyecto tiene metadata SEO basica, sitemap y build estable.

