ALTER TABLE graph_edges DROP COLUMN updated_at, DROP COLUMN created_at;
ALTER TABLE graph_nodes DROP COLUMN updated_at, DROP COLUMN created_at;
ALTER TABLE cloud_functions DROP COLUMN updated_at, DROP COLUMN created_at;
ALTER TABLE resources DROP COLUMN updated_at, DROP COLUMN created_at;
ALTER TABLE user_projects_habilitations DROP COLUMN updated_at, DROP COLUMN created_at;
ALTER TABLE users DROP COLUMN updated_at, DROP COLUMN created_at;
ALTER TABLE projects DROP COLUMN updated_at, DROP COLUMN created_at;
ALTER TABLE organizations DROP COLUMN updated_at, DROP COLUMN created_at;