INSERT INTO categories (name, slug, description) VALUES
	('Frontend', 'frontend', 'Frameworks, component libraries and tooling for frontend development.'),
	('Backend', 'backend', 'APIs, frameworks and server-side developer tools.'),
	('Database', 'database', 'Databases, query tools and persistence platforms.'),
	('DevOps', 'devops', 'Deployment, CI, infrastructure and observability tools.'),
	('AI', 'ai', 'AI APIs, coding assistants and machine learning developer tools.')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO tags (name, slug) VALUES
	('React', 'react'),
	('TypeScript', 'typescript'),
	('Go', 'go'),
	('PostgreSQL', 'postgresql'),
	('Open Source', 'open-source'),
	('CLI', 'cli'),
	('API', 'api')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO tools (
	name,
	slug,
	short_description,
	long_description,
	website_url,
	github_url,
	docs_url,
	pricing_type,
	category_id,
	platform,
	is_open_source,
	status
)
VALUES (
	'Astro',
	'astro',
	'Framework web para crear sitios rapidos orientados a contenido.',
	'Astro permite crear sitios estaticos con excelente rendimiento, integraciones de UI y una arquitectura ideal para contenido tecnico.',
	'https://astro.build',
	'https://github.com/withastro/astro',
	'https://docs.astro.build',
	'open_source',
	(SELECT id FROM categories WHERE slug = 'frontend'),
	'web',
	true,
	'published'
)
ON CONFLICT (slug) DO NOTHING;
