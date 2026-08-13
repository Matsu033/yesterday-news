CREATE TABLE IF NOT EXISTS news (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(500) NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    category VARCHAR(100) NOT NULL DEFAULT '一般',
    source VARCHAR(255) NOT NULL DEFAULT '',
    published_at TIMESTAMPTZ NOT NULL,
    image_url TEXT NOT NULL DEFAULT '',
    article_url TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT news_article_url_unique UNIQUE (article_url)
);

CREATE INDEX IF NOT EXISTS news_published_at_index
    ON news (published_at DESC);

CREATE INDEX IF NOT EXISTS news_category_index
    ON news (category);