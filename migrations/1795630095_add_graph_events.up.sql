CREATE TABLE graph_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID NOT NULL,
    nodes_id UUID[] DEFAULT '{}',
    edges_id UUID[] DEFAULT '{}',
    deleted_nodes_id UUID[] DEFAULT '{}',
    deleted_edges_id UUID[] DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_graph_events_project_id
        FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);