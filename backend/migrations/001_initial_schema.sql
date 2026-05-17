CREATE TABLE categories (
	id BIGSERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	slug TEXT NOT NULL UNIQUE,
	description TEXT NOT NULL DEFAULT '',
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE tags (
	id BIGSERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	slug TEXT NOT NULL UNIQUE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE tools (
	id BIGSERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	slug TEXT NOT NULL UNIQUE,
	short_description TEXT NOT NULL,
	long_description TEXT NOT NULL DEFAULT '',
	website_url TEXT NOT NULL,
	github_url TEXT,
	docs_url TEXT,
	logo_url TEXT,
	pricing_type TEXT NOT NULL DEFAULT 'unknown',
	category_id BIGINT NOT NULL REFERENCES categories(id),
	platform TEXT NOT NULL DEFAULT 'web',
	is_open_source BOOLEAN NOT NULL DEFAULT false,
	status TEXT NOT NULL DEFAULT 'draft',
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	CONSTRAINT tools_status_check CHECK (status IN ('draft', 'published', 'archived')),
	CONSTRAINT tools_pricing_type_check CHECK (pricing_type IN ('free', 'freemium', 'paid', 'open_source', 'unknown'))
);

CREATE TABLE tool_tags (
	tool_id BIGINT NOT NULL REFERENCES tools(id) ON DELETE CASCADE,
	tag_id BIGINT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
	PRIMARY KEY (tool_id, tag_id)
);

CREATE TABLE submissions (
	id BIGSERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	website_url TEXT NOT NULL,
	description TEXT NOT NULL,
	github_url TEXT,
	docs_url TEXT,
	pricing_type TEXT,
	suggested_category TEXT,
	suggested_tags TEXT[] NOT NULL DEFAULT '{}',
	status TEXT NOT NULL DEFAULT 'pending',
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	CONSTRAINT submissions_status_check CHECK (status IN ('pending', 'approved', 'rejected'))
);

CREATE TABLE collections (
	id BIGSERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	slug TEXT NOT NULL UNIQUE,
	description TEXT NOT NULL DEFAULT '',
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE collection_tools (
	collection_id BIGINT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
	tool_id BIGINT NOT NULL REFERENCES tools(id) ON DELETE CASCADE,
	position INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (collection_id, tool_id)
);

CREATE INDEX tools_category_id_idx ON tools(category_id);
CREATE INDEX tools_status_idx ON tools(status);
CREATE INDEX tools_pricing_type_idx ON tools(pricing_type);
CREATE INDEX tools_platform_idx ON tools(platform);
CREATE INDEX tools_search_idx ON tools USING GIN (
	to_tsvector('simple', name || ' ' || short_description || ' ' || long_description)
);
CREATE INDEX tool_tags_tag_id_idx ON tool_tags(tag_id);
CREATE INDEX submissions_status_idx ON submissions(status);
