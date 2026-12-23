-- name: ListCMSPages :many
SELECT * FROM cms_pages ORDER BY slug <> '', slug;

-- name: GetCMSPage :one
SELECT * FROM cms_pages WHERE id = @id;

-- name: GetCMSPageForUpdate :one
SELECT * FROM cms_pages WHERE id = @id FOR UPDATE;

-- name: GetPublishedCMSPage :one
SELECT slug, published, published_at FROM cms_pages WHERE slug = @slug AND published IS NOT NULL;

-- name: CMSSlugTaken :one
SELECT EXISTS (SELECT 1 FROM cms_pages WHERE slug = @slug AND id <> @id);

-- name: InsertCMSPage :exec
INSERT INTO cms_pages (id, slug, draft, updated_by) VALUES (@id, @slug, @draft, @updated_by);

-- name: SaveCMSDraft :exec
UPDATE cms_pages SET slug = @slug, draft = @draft, updated_at = now(), updated_by = @updated_by WHERE id = @id;

-- name: PublishCMSPage :exec
UPDATE cms_pages SET published = draft, published_files = @files, published_at = now(), updated_at = now(), updated_by = @updated_by
WHERE id = @id;

-- name: UnpublishCMSPage :exec
UPDATE cms_pages SET published = NULL, published_files = '{}', published_at = NULL, updated_at = now(), updated_by = @updated_by
WHERE id = @id;

-- name: DeleteCMSPage :exec
DELETE FROM cms_pages WHERE id = @id;

-- name: GetCMSSite :one
SELECT content FROM cms_site WHERE id = 'site';

-- name: SaveCMSSite :exec
INSERT INTO cms_site (id, content, updated_by) VALUES ('site', @content, @updated_by)
ON CONFLICT (id) DO UPDATE SET content = EXCLUDED.content, updated_at = now(), updated_by = EXCLUDED.updated_by;
