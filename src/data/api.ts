import { categories as localCategories } from "@data/categories";
import { tools as localTools, type PricingType, type Tool } from "@data/tools";
import { slugify } from "@utils/format";

export const API_BASE_URL =
  import.meta.env.PUBLIC_API_URL?.replace(/\/$/, "") ?? "https://api-production-02c1.up.railway.app";

type ApiCategory = {
  id: number;
  name: string;
  slug: string;
  description: string;
};

type ApiTag = {
  id: number;
  name: string;
  slug: string;
};

type ApiTool = {
  id: number;
  name: string;
  slug: string;
  shortDescription: string;
  longDescription: string;
  websiteUrl: string;
  githubUrl?: string;
  docsUrl?: string;
  logoUrl?: string;
  pricingType: string;
  platform: string;
  isOpenSource: boolean;
  category: ApiCategory;
  tags: ApiTag[];
  createdAt: string;
  updatedAt: string;
};

export type DirectoryCategory = {
  name: string;
  slug: string;
  description: string;
  signal: string;
  count?: number;
};

type ToolQuery = {
  q?: string;
  category?: string;
  pricing?: string;
  platform?: string;
  tag?: string;
};

const categorySignals: Record<string, string> = {
  ai: "AI",
  backend: "API",
  database: "SQL",
  devops: "OPS",
  frontend: "UI",
  analytics: "EVT",
  testing: "QA"
};

const accents = ["#b65f2a", "#126f77", "#6b3f68", "#c7f042", "#d6a935", "#2f7d32"];

const pricingLabels: Record<string, PricingType> = {
  free: "Free",
  freemium: "Freemium",
  paid: "Paid",
  open_source: "Open Source",
  "open source": "Open Source"
};

const pricingParams: Record<string, string> = {
  Free: "free",
  Freemium: "freemium",
  Paid: "paid",
  "Open Source": "open_source",
  free: "free",
  freemium: "freemium",
  paid: "paid",
  open_source: "open_source"
};

const normalizePricing = (value: string): PricingType => pricingLabels[value] ?? pricingLabels[value.toLowerCase()] ?? "Freemium";

const normalizePlatform = (value: string) =>
  value
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean)
    .map((item) => item.charAt(0).toUpperCase() + item.slice(1));

const normalizeCategory = (category: ApiCategory): DirectoryCategory => ({
  name: category.name,
  slug: category.slug,
  description: category.description,
  signal: categorySignals[category.slug] ?? category.name.slice(0, 3).toUpperCase()
});

const normalizeTool = (tool: ApiTool, index: number): Tool => {
  const pricing = normalizePricing(tool.pricingType);
  const tags = tool.tags?.map((tag) => tag.name) ?? [];
  const categoryName = tool.category?.name ?? "Tools";

  return {
    name: tool.name,
    slug: tool.slug,
    shortDescription: tool.shortDescription,
    longDescription: tool.longDescription,
    websiteUrl: tool.websiteUrl,
    githubUrl: tool.githubUrl,
    docsUrl: tool.docsUrl,
    pricing,
    category: categoryName,
    platforms: normalizePlatform(tool.platform || "web"),
    tags: tags.length > 0 ? tags : [categoryName, pricing],
    stack: tags.length > 0 ? tags : [categoryName],
    isOpenSource: tool.isOpenSource,
    featured: index < 3,
    popularity: Math.max(75, 96 - index * 4),
    addedAt: tool.createdAt?.slice(0, 10) ?? new Date().toISOString().slice(0, 10),
    useCases: [`${categoryName} workflows`, "Technical evaluation", "Stack comparison"],
    pros: ["Available from the live API", "Includes official links", "Ready for catalog filtering"],
    cons: ["Editorial pros and cons can be expanded from admin data"],
    alternatives: localTools.filter((item) => item.slug !== tool.slug).slice(0, 3).map((item) => item.name),
    accent: accents[index % accents.length]
  };
};

const fetchJSON = async <T>(path: string): Promise<T> => {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    headers: { Accept: "application/json" }
  });

  if (!response.ok) {
    throw new Error(`API request failed: ${response.status} ${path}`);
  }

  return response.json() as Promise<T>;
};

export const toPricingParam = (value: string) => pricingParams[value] ?? value;

export async function fetchTools(query: ToolQuery = {}): Promise<Tool[]> {
  try {
    const params = new URLSearchParams();
    if (query.q) params.set("q", query.q);
    if (query.category) params.set("category", query.category);
    if (query.pricing) params.set("pricing", toPricingParam(query.pricing));
    if (query.platform) params.set("platform", query.platform.toLowerCase());
    if (query.tag) params.set("tag", slugify(query.tag));

    const suffix = params.toString() ? `?${params.toString()}` : "";
    const apiTools = await fetchJSON<ApiTool[]>(`/api/tools${suffix}`);
    return apiTools.map(normalizeTool);
  } catch {
    return localTools;
  }
}

export async function fetchToolBySlug(slug: string): Promise<Tool | undefined> {
  try {
    const apiTool = await fetchJSON<ApiTool>(`/api/tools/${slug}`);
    return normalizeTool(apiTool, 0);
  } catch {
    return localTools.find((tool) => tool.slug === slug);
  }
}

export async function fetchCategories(): Promise<DirectoryCategory[]> {
  try {
    const apiCategories = await fetchJSON<ApiCategory[]>("/api/categories");
    return apiCategories.map(normalizeCategory);
  } catch {
    return localCategories;
  }
}

export async function fetchCategoryBySlug(slug: string): Promise<DirectoryCategory | undefined> {
  const categories = await fetchCategories();
  return categories.find((category) => category.slug === slug);
}

export const withCategoryCounts = (categories: DirectoryCategory[], tools: Tool[]) =>
  categories.map((category) => ({
    ...category,
    count: tools.filter((tool) => slugify(tool.category) === category.slug || tool.category.toLowerCase() === category.name.toLowerCase()).length
  }));
