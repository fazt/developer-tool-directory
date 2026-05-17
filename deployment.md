# Deployment - Developer Tool Directory

Este documento describe como se desplegaran los proyectos definidos en `PLANNING.md`: frontend estatico en Astro, API en Go y base de datos PostgreSQL.

## Resumen De Arquitectura

```txt
Usuario
  -> CDN / Hosting estatico
  -> Frontend Astro
  -> API Go
  -> PostgreSQL
```

El frontend se generara como sitio estatico. La API Go expondra datos dinamicos, busqueda, submissions y futuro admin. PostgreSQL sera la fuente de verdad.

## Proveedores Recomendados

### Frontend

Proveedor recomendado para MVP:

- Cloudflare Pages

Alternativas:

- Vercel
- Netlify

Motivo: Astro funciona muy bien como sitio estatico, y Cloudflare Pages ofrece CDN rapido, deploy simple desde Git y buen soporte para dominios.

### API

Proveedor recomendado para MVP:

- Railway

Alternativas:

- Fly.io
- Render
- VPS propio

Motivo: Railway simplifica deploys de servicios Go, variables de entorno, logs y conexion con PostgreSQL.

### Base De Datos

Proveedor recomendado para MVP:

- Railway Postgres

Alternativas:

- Neon
- Supabase Postgres
- Instancia propia

Motivo: usar Railway para API y base de datos reduce friccion inicial. Mas adelante se puede mover PostgreSQL a Neon o Supabase si conviene separar infraestructura.

## Estrategia Por Fases

## Fase 1 - Frontend Estatico

Objetivo: publicar el directorio como sitio estatico con datos locales o JSON mock.

Deploy:

1. Crear el proyecto Astro.
2. Configurar Tailwind CSS y componentes base.
3. Guardar datos iniciales en archivos JSON.
4. Generar paginas estaticas para home, tools, categories y detalles.
5. Conectar el repositorio a Cloudflare Pages.
6. Configurar el comando de build:

```txt
npm run build
```

7. Configurar el directorio de salida:

```txt
dist
```

Resultado esperado: el sitio queda disponible en una URL publica de Cloudflare Pages sin depender todavia de la API.

## Fase 2 - API Go Y PostgreSQL

Objetivo: desplegar la API y conectar los datos dinamicos.

Deploy:

1. Crear el servicio Go con Chi.
2. Configurar conexion a PostgreSQL usando `DATABASE_URL`.
3. Crear migraciones para las tablas definidas en el plan:

```txt
tools
categories
tags
tool_tags
submissions
collections
collection_tools
```

4. Implementar endpoints publicos:

```txt
GET /api/tools
GET /api/tools/:slug
GET /api/categories
GET /api/categories/:slug/tools
GET /api/tags
GET /api/search?q=
POST /api/submissions
```

5. Crear un proyecto en Railway.
6. Agregar un servicio PostgreSQL.
7. Agregar un servicio para la API Go.
8. Configurar variables de entorno:

```txt
DATABASE_URL=
PORT=
APP_ENV=production
ALLOWED_ORIGINS=
```

9. Configurar el comando de build de la API segun la estructura final del proyecto.
10. Configurar health check:

```txt
GET /health
```

Resultado esperado: la API queda disponible en una URL publica y puede leer/escribir en PostgreSQL.

## Fase 3 - Exportacion De Datos Para Astro

Objetivo: mantener Astro como sitio estatico, pero alimentado por datos reales.

Flujo recomendado:

1. PostgreSQL se mantiene como fuente de verdad.
2. La API o un script interno exporta herramientas, categorias, tags, colecciones y comparaciones a JSON.
3. Astro consume esos JSON durante el build.
4. Cloudflare Pages genera HTML estatico optimizado para SEO.

Ejemplo de flujo:

```txt
PostgreSQL
  -> export script
  -> JSON
  -> Astro build
  -> Cloudflare Pages
```

Este enfoque permite buen rendimiento y buen SEO sin convertir el frontend en una app dependiente de llamadas runtime para todo.

## Fase 4 - Submissions Y Admin

Objetivo: aceptar herramientas nuevas y preparar el panel admin.

Deploy:

1. El formulario `/submit` enviara datos a:

```txt
POST /api/submissions
```

2. La API guardara submissions con estado pendiente.
3. El admin futuro usara endpoints protegidos:

```txt
POST /api/admin/tools
PATCH /api/admin/tools/:id
DELETE /api/admin/tools/:id
GET /api/admin/submissions
PATCH /api/admin/submissions/:id/approve
PATCH /api/admin/submissions/:id/reject
```

4. Cuando una submission sea aprobada, se actualizara PostgreSQL.
5. Despues de cambios editoriales, se ejecutara un nuevo build del frontend.

Para MVP, el rebuild puede hacerse manualmente desde Cloudflare Pages. Mas adelante se puede automatizar con webhook.

## Variables De Entorno

### Frontend Astro

```txt
PUBLIC_API_URL=
SITE_URL=
```

Si el frontend solo usa JSON en build time, `PUBLIC_API_URL` puede no ser necesaria al inicio.

### API Go

```txt
DATABASE_URL=
PORT=
APP_ENV=production
ALLOWED_ORIGINS=https://example.com
```

### Exportador De Datos

```txt
DATABASE_URL=
EXPORT_OUTPUT_DIR=
```

## Dominios

Configuracion recomendada:

```txt
developer-tool-directory.com        -> Frontend Astro
api.developer-tool-directory.com    -> API Go
```

Para entornos de prueba:

```txt
staging.developer-tool-directory.com
api-staging.developer-tool-directory.com
```

## CI/CD

### Frontend

Trigger:

- Push a `main`.

Pasos:

```txt
npm install
npm run build
```

Checks recomendados:

```txt
npm run lint
npm run build
```

### API

Trigger:

- Push a `main`.

Pasos:

```txt
go test ./...
go build ./...
```

Checks recomendados:

```txt
go test ./...
go vet ./...
```

## Migraciones

Las migraciones de PostgreSQL deben ejecutarse antes de publicar cambios que dependan de nuevas tablas o columnas.

Flujo recomendado:

1. Crear migracion.
2. Probar migracion localmente.
3. Aplicar migracion en staging.
4. Desplegar API en staging.
5. Validar endpoints.
6. Aplicar migracion en produccion.
7. Desplegar API en produccion.
8. Ejecutar exportacion de datos si el frontend depende de cambios nuevos.
9. Rebuild del frontend.

## SEO Y Archivos Estaticos

El frontend debe generar:

```txt
sitemap.xml
robots.txt
metadata por pagina
Open Graph por herramienta
paginas canonicas
```

Las paginas prioritarias para SEO son:

- `/tools/[slug]`
- `/categories/[slug]`
- `/compare`
- paginas futuras tipo `A vs B`

## Seguridad Basica

API:

- Validar payloads de `POST /api/submissions`.
- Limitar tamano de requests.
- Configurar CORS con `ALLOWED_ORIGINS`.
- No exponer credenciales en el frontend.
- Agregar rate limiting para submissions y busqueda.
- Proteger endpoints admin con autenticacion antes de habilitarlos.

Base de datos:

- Usar backups automaticos.
- Separar base de datos de staging y produccion.
- Usar roles con permisos minimos cuando sea posible.

## Observabilidad

Para el MVP:

- Logs del servicio Go en Railway.
- Logs de deploy en Cloudflare Pages.
- Health check `/health`.

Mas adelante:

- Monitoreo de errores.
- Metricas de latencia.
- Alertas para errores 5xx.
- Registro de busquedas sin resultados para mejorar contenido.

## Entornos

### Local

Uso para desarrollo diario.

```txt
Astro local
API Go local
PostgreSQL local o remoto de staging
```

### Staging

Uso para validar cambios antes de produccion.

```txt
Cloudflare Pages preview
Railway staging API
PostgreSQL staging
```

### Produccion

Uso publico.

```txt
Cloudflare Pages production
Railway production API
PostgreSQL production
```

## Orden Recomendado De Implementacion

1. Publicar frontend estatico en Cloudflare Pages.
2. Crear JSON mock y rutas estaticas en Astro.
3. Crear API Go con health check.
4. Desplegar API en Railway.
5. Crear PostgreSQL en Railway.
6. Implementar schema y migraciones.
7. Conectar submissions.
8. Crear exportador de datos a JSON.
9. Hacer que Astro consuma datos exportados.
10. Agregar sitemap, metadata y Open Graph.
11. Automatizar rebuilds del frontend.
12. Agregar admin.

## Decision Para MVP

Para el MVP se usara esta combinacion:

```txt
Frontend: Cloudflare Pages
API: Railway
Base de datos: Railway Postgres
Datos para Astro: JSON generado desde PostgreSQL
Rebuilds: manuales al inicio, webhooks despues
```

Esta decision mantiene el proyecto simple, barato de operar y preparado para escalar sin cambiar la arquitectura principal.
