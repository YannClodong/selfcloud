ALTER TABLE projects DROP CONSTRAINT IF EXISTS unique_project_name_by_organization;
ALTER TABLE projects ADD CONSTRAINT unique_project_name_by_organization UNIQUE (name, organization_id);
ALTER TABLE users DROP CONSTRAINT IF EXISTS unique_user_email;
ALTER TABLE users ADD CONSTRAINT unique_user_email UNIQUE (email);
ALTER TABLE user_projects_habilitations DROP CONSTRAINT IF EXISTS unique_user_project_habilitation;
ALTER TABLE user_projects_habilitations ADD CONSTRAINT unique_user_project_habilitation UNIQUE (user_id, project_id);

CREATE TABLE resources (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    project_id UUID NOT NULL,
    type VARCHAR(255) NOT NULL,
    description TEXT,
    CONSTRAINT unique_resource_name_by_project UNIQUE (name, project_id),
    CONSTRAINT fk_resources_project_id
        FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

INSERT INTO resources (id, name, project_id, type, description)
SELECT id, name, project_id, 'cloudfunction', description FROM cloud_functions;

ALTER TABLE cloud_functions DROP CONSTRAINT fk_cloud_functions_project_id;
ALTER TABLE cloud_functions DROP COLUMN project_id;
ALTER TABLE cloud_functions RENAME COLUMN id TO resource_id;
ALTER TABLE cloud_functions ALTER COLUMN resource_id DROP DEFAULT;
ALTER TABLE cloud_functions ADD CONSTRAINT fk_cloud_functions_resource_id
    FOREIGN KEY (resource_id) REFERENCES resources(id) ON DELETE CASCADE;

CREATE TABLE graph_nodes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID NOT NULL,
    position_x FLOAT NOT NULL,
    position_y FLOAT NOT NULL,
    resource_id UUID,
    CONSTRAINT fk_graph_nodes_project_id
        FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    CONSTRAINT fk_graph_nodes_resource_id
        FOREIGN KEY (resource_id) REFERENCES resources(id) ON DELETE CASCADE
);

CREATE TABLE graph_edges (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    source_id UUID NOT NULL,
    target_id UUID NOT NULL,
    source_handle VARCHAR(255) NOT NULL,
    target_handle VARCHAR(255) NOT NULL,
    resource_id UUID,
    CONSTRAINT fk_graph_edges_source_node_id
        FOREIGN KEY (source_id) REFERENCES graph_nodes(id) ON DELETE CASCADE,
    CONSTRAINT fk_graph_edges_target_node_id
        FOREIGN KEY (target_id) REFERENCES graph_nodes(id) ON DELETE CASCADE,
    CONSTRAINT fk_graph_edges_resource_id
        FOREIGN KEY (resource_id) REFERENCES resources(id) ON DELETE CASCADE
);
