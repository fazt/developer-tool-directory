export type PricingType = "Free" | "Freemium" | "Paid" | "Open Source";

export type Tool = {
  name: string;
  slug: string;
  shortDescription: string;
  longDescription: string;
  websiteUrl: string;
  githubUrl?: string;
  docsUrl?: string;
  changelogUrl?: string;
  pricing: PricingType;
  category: string;
  platforms: string[];
  tags: string[];
  stack: string[];
  isOpenSource: boolean;
  featured?: boolean;
  popularity: number;
  addedAt: string;
  useCases: string[];
  pros: string[];
  cons: string[];
  alternatives: string[];
  accent: string;
};

export const tools: Tool[] = [
  {
    name: "Astro",
    slug: "astro",
    shortDescription: "Framework para sitios estaticos y contenido rapido.",
    longDescription: "Astro combina componentes reutilizables, islands interactivas y salida estatica para construir sitios de documentacion, marketing tecnico y directorios con muy poco JavaScript enviado al navegador.",
    websiteUrl: "https://astro.build",
    githubUrl: "https://github.com/withastro/astro",
    docsUrl: "https://docs.astro.build",
    pricing: "Open Source",
    category: "Frontend",
    platforms: ["Web", "Node"],
    tags: ["SSG", "Content", "Components"],
    stack: ["TypeScript", "Markdown", "Vite"],
    isOpenSource: true,
    featured: true,
    popularity: 96,
    addedAt: "2026-05-01",
    useCases: ["Sitios estaticos", "Documentacion", "Blogs tecnicos"],
    pros: ["Excelente performance por defecto", "Arquitectura simple para contenido", "Integraciones maduras"],
    cons: ["La interactividad compleja requiere decisiones de arquitectura"],
    alternatives: ["Next.js", "Eleventy", "Nuxt"],
    accent: "#b65f2a"
  },
  {
    name: "PostHog",
    slug: "posthog",
    shortDescription: "Analitica de producto, feature flags y session replay.",
    longDescription: "PostHog centraliza analitica de producto, eventos, experimentos, funnels y grabaciones para equipos que quieren entender como se usa una aplicacion sin coser varias herramientas separadas.",
    websiteUrl: "https://posthog.com",
    githubUrl: "https://github.com/PostHog/posthog",
    docsUrl: "https://posthog.com/docs",
    pricing: "Freemium",
    category: "Analytics",
    platforms: ["Cloud", "Self-hosted"],
    tags: ["Product Analytics", "Feature Flags", "Replay"],
    stack: ["Python", "ClickHouse", "React"],
    isOpenSource: true,
    featured: true,
    popularity: 92,
    addedAt: "2026-04-28",
    useCases: ["Medicion de producto", "Experimentos", "Debug de sesiones"],
    pros: ["Mucho producto en una sola suite", "Opcion self-hosted", "Buen ecosistema de SDKs"],
    cons: ["Puede sentirse amplio para equipos pequenos"],
    alternatives: ["Amplitude", "Mixpanel", "Plausible"],
    accent: "#126f77"
  },
  {
    name: "Railway",
    slug: "railway",
    shortDescription: "Deploy de apps, workers y bases de datos con poca friccion.",
    longDescription: "Railway permite desplegar servicios desde repositorios, provisionar bases de datos y manejar variables de entorno con una experiencia cuidada para equipos que necesitan moverse rapido.",
    websiteUrl: "https://railway.com",
    docsUrl: "https://docs.railway.com",
    pricing: "Paid",
    category: "DevOps",
    platforms: ["Cloud"],
    tags: ["Deploy", "Postgres", "Workers"],
    stack: ["Docker", "Node", "Go"],
    isOpenSource: false,
    featured: true,
    popularity: 89,
    addedAt: "2026-04-20",
    useCases: ["Deploy de MVP", "APIs pequenas", "Servicios internos"],
    pros: ["Provisionamiento rapido", "Buena UX para variables y logs", "Plantillas utiles"],
    cons: ["Costos dependen del uso real"],
    alternatives: ["Fly.io", "Render", "Vercel"],
    accent: "#6b3f68"
  },
  {
    name: "Insomnia",
    slug: "insomnia",
    shortDescription: "Cliente API para probar REST, GraphQL y gRPC.",
    longDescription: "Insomnia ayuda a explorar APIs, guardar colecciones y compartir requests con equipos que trabajan sobre servicios HTTP o contratos GraphQL.",
    websiteUrl: "https://insomnia.rest",
    githubUrl: "https://github.com/Kong/insomnia",
    docsUrl: "https://docs.insomnia.rest",
    pricing: "Freemium",
    category: "API",
    platforms: ["macOS", "Windows", "Linux"],
    tags: ["REST", "GraphQL", "gRPC"],
    stack: ["Electron", "JavaScript"],
    isOpenSource: true,
    popularity: 83,
    addedAt: "2026-05-09",
    useCases: ["Pruebas de endpoints", "Colecciones compartidas", "Debug de headers"],
    pros: ["Interfaz clara", "Soporta varios protocolos", "Buen manejo de entornos"],
    cons: ["Sincronizacion avanzada ligada a cuenta"],
    alternatives: ["Postman", "Bruno", "HTTPie"],
    accent: "#c7f042"
  },
  {
    name: "Turso",
    slug: "turso",
    shortDescription: "SQLite distribuido para aplicaciones edge.",
    longDescription: "Turso ofrece bases de datos compatibles con SQLite con replicas geograficas, ideal para aplicaciones que quieren latencia baja y un modelo de datos sencillo.",
    websiteUrl: "https://turso.tech",
    docsUrl: "https://docs.turso.tech",
    pricing: "Freemium",
    category: "Database",
    platforms: ["Cloud", "Edge"],
    tags: ["SQLite", "Edge", "Database"],
    stack: ["SQLite", "libSQL"],
    isOpenSource: true,
    popularity: 78,
    addedAt: "2026-05-12",
    useCases: ["Apps edge", "Prototipos", "Lecturas distribuidas"],
    pros: ["Modelo SQLite familiar", "Replicacion global", "CLI rapida"],
    cons: ["No reemplaza todos los casos de Postgres"],
    alternatives: ["Neon", "Supabase", "PlanetScale"],
    accent: "#d6a935"
  },
  {
    name: "Playwright",
    slug: "playwright",
    shortDescription: "Automatizacion y testing end-to-end moderno.",
    longDescription: "Playwright permite probar aplicaciones web en navegadores reales, automatizar flujos criticos y generar trazas utiles para depurar fallas visuales o funcionales.",
    websiteUrl: "https://playwright.dev",
    githubUrl: "https://github.com/microsoft/playwright",
    docsUrl: "https://playwright.dev/docs/intro",
    pricing: "Open Source",
    category: "Testing",
    platforms: ["Node", "Python", ".NET", "Java"],
    tags: ["E2E", "Browser", "QA"],
    stack: ["TypeScript", "Chromium", "WebKit"],
    isOpenSource: true,
    popularity: 94,
    addedAt: "2026-05-06",
    useCases: ["E2E testing", "Screenshots", "Flujos de regresion"],
    pros: ["Trazas excelentes", "Multi navegador", "API consistente"],
    cons: ["Las suites grandes exigen disciplina"],
    alternatives: ["Cypress", "Selenium", "WebdriverIO"],
    accent: "#2f7d32"
  }
];

export const getToolBySlug = (slug: string) => tools.find((tool) => tool.slug === slug);
