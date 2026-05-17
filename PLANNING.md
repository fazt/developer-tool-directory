# Developer Tool Directory - Planning

## Vision

Crear un indice estatico de herramientas para desarrolladores, con una experiencia parecida a un marketplace, pero enfocado en informar, descubrir, comparar y guardar referencias utiles.

El sitio debe priorizar:

- Descubrimiento rapido de herramientas.
- Buen SEO para paginas de herramientas, categorias y comparaciones.
- UI clara, densa y profesional.
- Fichas tecnicas utiles para tomar decisiones.
- Arquitectura simple y escalable.

## Stack

### Frontend

- Astro
- TypeScript
- Tailwind CSS
- Componentes Astro reutilizables
- Sitio puramente estatico

### API

- Go
- Router recomendado: Chi
- Driver PostgreSQL recomendado: pgx
- Generacion SQL opcional: sqlc

### Base de Datos

- PostgreSQL

### Deploy

- Frontend: Cloudflare Pages, Vercel o Netlify
- API: Railway, Fly.io, Render o VPS
- Base de datos: Railway Postgres, Neon, Supabase Postgres o instancia propia

## Arquitectura General

Astro genera el sitio estatico con paginas para home, exploracion, categorias, herramientas y comparaciones.

La API en Go sirve como backend para datos dinamicos, busqueda, envios de herramientas y futuro panel admin.

PostgreSQL sera la fuente principal de datos. Para el MVP, Astro puede consumir datos en build time desde JSON exportado o desde la API.

## Rutas Del Frontend

```txt
/
/tools
/tools/[slug]
/categories
/categories/[slug]
/collections
/compare
/submit
```

## Componentes UI

```txt
Header.astro
Footer.astro
SearchBar.astro
ToolCard.astro
ToolGrid.astro
CategoryCard.astro
FilterSidebar.astro
TagBadge.astro
PricingBadge.astro
PlatformBadge.astro
ToolDetailHero.astro
ToolLinks.astro
ScreenshotGallery.astro
ComparisonTable.astro
SubmitToolForm.astro
EmptyState.astro
```

## Paginas Principales

### Home

- Buscador principal.
- Categorias destacadas.
- Herramientas populares.
- Herramientas nuevas.
- Colecciones curadas.

Ejemplos de colecciones:

- Frontend essentials
- APIs para IA
- DevOps toolkit
- Open source gems
- Herramientas para productividad dev

### Exploracion De Herramientas

- Grid de herramientas.
- Busqueda.
- Filtros por categoria.
- Filtros por precio.
- Filtros por plataforma.
- Filtros por stack o tecnologia.
- Orden por popularidad, reciente, open source o destacado.

### Detalle De Herramienta

- Logo.
- Nombre.
- Descripcion corta.
- Descripcion larga.
- Sitio oficial.
- Links a GitHub, docs, API o changelog.
- Tags.
- Categoria.
- Pricing.
- Plataformas.
- Casos de uso.
- Pros y contras.
- Alternativas.
- Herramientas similares.

### Categorias

- Listado de categorias.
- Pagina por categoria con herramientas relacionadas.
- Texto SEO breve para explicar cada categoria.

### Comparaciones

- Paginas tipo `A vs B`.
- Tabla comparativa.
- Mejor opcion segun caso de uso.
- Links a cada herramienta.

### Enviar Herramienta

- Formulario publico.
- Campos basicos:
  - Nombre
  - URL oficial
  - Categoria
  - Descripcion
  - GitHub
  - Docs
  - Pricing
  - Tags sugeridos

## Endpoints API

### Publicos

```txt
GET /api/tools
GET /api/tools/:slug
GET /api/categories
GET /api/categories/:slug/tools
GET /api/tags
GET /api/search?q=
POST /api/submissions
```

### Admin Futuro

```txt
POST /api/admin/tools
PATCH /api/admin/tools/:id
DELETE /api/admin/tools/:id
GET /api/admin/submissions
PATCH /api/admin/submissions/:id/approve
PATCH /api/admin/submissions/:id/reject
```

## Modelo De Datos Inicial

### tools

```txt
id
name
slug
short_description
long_description
website_url
github_url
docs_url
logo_url
pricing_type
category_id
platform
is_open_source
status
created_at
updated_at
```

### categories

```txt
id
name
slug
description
created_at
updated_at
```

### tags

```txt
id
name
slug
created_at
updated_at
```

### tool_tags

```txt
tool_id
tag_id
```

### submissions

```txt
id
name
website_url
description
github_url
docs_url
pricing_type
suggested_category
suggested_tags
status
created_at
updated_at
```

### collections

```txt
id
name
slug
description
created_at
updated_at
```

### collection_tools

```txt
collection_id
tool_id
position
```

## Estrategia De Datos Para MVP

La opcion recomendada para comenzar:

1. PostgreSQL como fuente de verdad.
2. Script de exportacion a JSON para builds estaticos.
3. Astro genera paginas desde los JSON.
4. Go API maneja submissions y busqueda.
5. Mas adelante, agregar admin y rebuild automatico.

## MVP

### Fase 1 - UI Estatica

- Home.
- Pagina de exploracion.
- Cards de herramientas.
- Paginas de detalle usando data local.
- Categorias.
- Formulario visual de envio.

### Fase 2 - API Y Base De Datos

- Crear schema PostgreSQL.
- Implementar API Go.
- Conectar submissions.
- Crear endpoint de busqueda.
- Crear exportador de datos para Astro.

### Fase 3 - Contenido Y SEO

- Paginas por categoria.
- Metadata por herramienta.
- Open Graph.
- Sitemap.
- Paginas comparativas.

### Fase 4 - Admin

- Revisar submissions.
- Aprobar o rechazar herramientas.
- Editar herramientas.
- Gestionar categorias y tags.

## Criterios De UI

- Interfaz compacta y clara.
- Cards de herramientas faciles de escanear.
- Tags visibles.
- Filtros utiles y rapidos.
- Busqueda protagonista.
- Nada de landing page decorativa como primera pantalla.
- La primera pantalla debe ser usable como directorio.

## Prioridad Recomendada

1. Crear el frontend Astro estatico.
2. Definir data mock en JSON.
3. Construir el sistema visual y componentes.
4. Crear API Go.
5. Crear schema PostgreSQL.
6. Conectar submissions.
7. Agregar busqueda y filtros reales.
8. Preparar SEO y deploy.
