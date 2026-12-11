import { type RouteConfig, index, route } from "@react-router/dev/routes";

export default [
    index("routes/home.tsx"),
    route("login", "routes/login.tsx"),
    
    route("projects", "routes/projects.tsx"),
    // route("projects/:projectId", "routes/projects/[projectId].tsx"),
    route("projects/:projectId/graph", "routes/projects/[projectId]/graph.tsx"),

    route("admin", "routes/admin.tsx"),
    route("admin/projects", "routes/admin/projects.tsx"),
    route("admin/projects/create", "routes/admin/projects/create.tsx"),
    route("admin/projects/:projectId", "routes/admin/projects/[projectId].tsx"),
    route("admin/projects/:projectId/users", "routes/admin/projects/[projectId]/users.tsx"),
    route("admin/projects/:projectId/users/add", "routes/admin/projects/[projectId]/add_user.tsx"),
    
    route("admin/organizations", "routes/admin/organizations.tsx"),
    route("admin/create-organization", "routes/admin/organizations/create.tsx"),
    route("admin/users", "routes/admin/users.tsx"),
    route("admin/set-user-organization", "routes/admin/users/set-organization.tsx"),

    route("refused", "routes/refused.tsx")
] satisfies RouteConfig;
