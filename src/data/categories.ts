import { tools } from "./tools";

export type Category = {
  name: string;
  slug: string;
  description: string;
  signal: string;
};

export const categories: Category[] = [
  {
    name: "Frontend",
    slug: "frontend",
    description: "Frameworks, librerias y utilidades para crear interfaces rapidas, accesibles y mantenibles.",
    signal: "UI"
  },
  {
    name: "API",
    slug: "api",
    description: "Clientes, gateways, documentacion y herramientas para disenar, probar y operar APIs.",
    signal: "HTTP"
  },
  {
    name: "DevOps",
    slug: "devops",
    description: "Deploy, observabilidad, infraestructura y automatizacion para mover software a produccion.",
    signal: "OPS"
  },
  {
    name: "Database",
    slug: "database",
    description: "Bases de datos, clientes, migraciones y plataformas de persistencia para productos modernos.",
    signal: "SQL"
  },
  {
    name: "Analytics",
    slug: "analytics",
    description: "Medicion de producto, eventos, experimentos y aprendizaje sobre comportamiento de usuarios.",
    signal: "EVT"
  },
  {
    name: "Testing",
    slug: "testing",
    description: "Testing funcional, visual, unitario y de integracion para reducir regresiones.",
    signal: "QA"
  }
];

export const categoryCounts = categories.map((category) => ({
  ...category,
  count: tools.filter((tool) => tool.category.toLowerCase() === category.name.toLowerCase()).length
}));

export const getCategoryBySlug = (slug: string) => categories.find((category) => category.slug === slug);
