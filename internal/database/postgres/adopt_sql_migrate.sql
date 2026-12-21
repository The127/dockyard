-- Adopts a database that sql-migrate created. It changes the tables so they
-- look like the ones the first golinq migration makes, and the golinq
-- migrations can go on from there.
--
-- The version column replaces the xmin of PostgreSQL as the version of a row.

ALTER TABLE blobs ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE blobs ALTER COLUMN version DROP DEFAULT;
ALTER TABLE files ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE files ALTER COLUMN version DROP DEFAULT;
ALTER TABLE manifests ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE manifests ALTER COLUMN version DROP DEFAULT;
ALTER TABLE pats ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE pats ALTER COLUMN version DROP DEFAULT;
ALTER TABLE project_accesses ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE project_accesses ALTER COLUMN version DROP DEFAULT;
ALTER TABLE projects ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE projects ALTER COLUMN version DROP DEFAULT;
ALTER TABLE repositories ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE repositories ALTER COLUMN version DROP DEFAULT;
ALTER TABLE repository_accesses ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE repository_accesses ALTER COLUMN version DROP DEFAULT;
ALTER TABLE repository_blobs ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE repository_blobs ALTER COLUMN version DROP DEFAULT;
ALTER TABLE tags ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE tags ALTER COLUMN version DROP DEFAULT;
ALTER TABLE tenants ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE tenants ALTER COLUMN version DROP DEFAULT;
ALTER TABLE users ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE users ALTER COLUMN version DROP DEFAULT;

UPDATE files SET size = length(data) WHERE size IS NULL;
ALTER TABLE files ALTER COLUMN size SET NOT NULL;
ALTER TABLE manifests ALTER COLUMN media_type DROP DEFAULT;

ALTER TABLE manifests RENAME CONSTRAINT manifests_blob_id_fkey TO fk_manifests_blob_id_blobs;
ALTER TABLE manifests RENAME CONSTRAINT manifests_repository_id_fkey TO fk_manifests_repository_id_repositories;
ALTER TABLE pats RENAME CONSTRAINT pats_user_id_fkey TO fk_pats_user_id_users;
ALTER TABLE project_accesses RENAME CONSTRAINT project_accesses_project_id_fkey TO fk_project_accesses_project_id_projects;
ALTER TABLE project_accesses RENAME CONSTRAINT project_accesses_user_id_fkey TO fk_project_accesses_user_id_users;
ALTER TABLE projects RENAME CONSTRAINT projects_tenant_id_fkey TO fk_projects_tenant_id_tenants;
ALTER TABLE repositories RENAME CONSTRAINT repositories_project_id_fkey TO fk_repositories_project_id_projects;
ALTER TABLE repositories RENAME CONSTRAINT repositories_readme_file_id_fkey TO fk_repositories_readme_file_id_files;
ALTER TABLE repository_accesses RENAME CONSTRAINT repository_accesses_repository_id_fkey TO fk_repository_accesses_repository_id_repositories;
ALTER TABLE repository_accesses RENAME CONSTRAINT repository_accesses_user_id_fkey TO fk_repository_accesses_user_id_users;
ALTER TABLE repository_blobs RENAME CONSTRAINT repository_blobs_blob_id_fkey TO fk_repository_blobs_blob_id_blobs;
ALTER TABLE repository_blobs RENAME CONSTRAINT repository_blobs_repository_id_fkey TO fk_repository_blobs_repository_id_repositories;
ALTER TABLE tags RENAME CONSTRAINT tags_manifest_id_fkey TO fk_tags_manifest_id_manifests;
ALTER TABLE tags RENAME CONSTRAINT tags_repository_id_fkey TO fk_tags_repository_id_repositories;
ALTER TABLE users RENAME CONSTRAINT users_tenant_id_fkey TO fk_users_tenant_id_tenants;

ALTER TABLE blobs DROP CONSTRAINT blobs_digest_key;
CREATE UNIQUE INDEX ix_blobs_digest ON blobs (digest);
ALTER TABLE manifests DROP CONSTRAINT manifests_repository_id_digest_key;
CREATE UNIQUE INDEX ix_manifests_repository_id_digest ON manifests (repository_id, digest);
ALTER TABLE project_accesses DROP CONSTRAINT project_accesses_project_id_user_id_key;
CREATE UNIQUE INDEX ix_project_accesses_project_id_user_id ON project_accesses (project_id, user_id);
ALTER TABLE projects DROP CONSTRAINT projects_tenant_id_slug_key;
CREATE UNIQUE INDEX ix_projects_tenant_id_slug ON projects (tenant_id, slug);
ALTER TABLE repositories DROP CONSTRAINT repositories_project_id_slug_key;
CREATE UNIQUE INDEX ix_repositories_project_id_slug ON repositories (project_id, slug);
ALTER TABLE repository_accesses DROP CONSTRAINT repository_accesses_repository_id_user_id_key;
CREATE UNIQUE INDEX ix_repository_accesses_repository_id_user_id ON repository_accesses (repository_id, user_id);
ALTER TABLE repository_blobs DROP CONSTRAINT repository_blobs_repository_id_blob_id_key;
CREATE UNIQUE INDEX ix_repository_blobs_repository_id_blob_id ON repository_blobs (repository_id, blob_id);
ALTER TABLE tags DROP CONSTRAINT tags_repository_id_name_key;
CREATE UNIQUE INDEX ix_tags_repository_id_name ON tags (repository_id, name);
ALTER TABLE tenants DROP CONSTRAINT tenants_slug_key;
CREATE UNIQUE INDEX ix_tenants_slug ON tenants (slug);
ALTER TABLE users DROP CONSTRAINT users_tenant_id_oidc_subject_key;
CREATE UNIQUE INDEX ix_users_tenant_id_oidc_subject ON users (tenant_id, oidc_subject);

CREATE INDEX ix_manifests_blob_id ON manifests (blob_id);
CREATE INDEX ix_pats_user_id ON pats (user_id);
CREATE INDEX ix_project_accesses_user_id ON project_accesses (user_id);
CREATE INDEX ix_repositories_readme_file_id ON repositories (readme_file_id);
CREATE INDEX ix_repository_accesses_user_id ON repository_accesses (user_id);
CREATE INDEX ix_repository_blobs_blob_id ON repository_blobs (blob_id);
CREATE INDEX ix_tags_manifest_id ON tags (manifest_id);
