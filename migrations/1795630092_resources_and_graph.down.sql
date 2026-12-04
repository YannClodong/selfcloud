DROP TABLE graph_edges;
DROP TABLE graph_nodes;

ALTER TABLE cloud_functions ADD COLUMN project_id UUID;
UPDATE cloud_functions SET project_id = resources.project_id
    FROM resources WHERE resources.id = cloud_functions.resource_id;
ALTER TABLE cloud_functions ALTER COLUMN project_id SET NOT NULL;
ALTER TABLE cloud_functions DROP CONSTRAINT fk_cloud_functions_resource_id;
ALTER TABLE cloud_functions RENAME COLUMN resource_id TO id;
ALTER TABLE cloud_functions ALTER COLUMN id SET DEFAULT uuid_generate_v4();
ALTER TABLE cloud_functions ADD CONSTRAINT fk_cloud_functions_project_id
    FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;
DROP TABLE resources;

ALTER TABLE user_projects_habilitations DROP CONSTRAINT unique_user_project_habilitation;
ALTER TABLE users DROP CONSTRAINT unique_user_email;
ALTER TABLE projects DROP CONSTRAINT unique_project_name_by_organization;
