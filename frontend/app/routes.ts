import { type RouteConfig, index, route } from "@react-router/dev/routes";

export default [
    index("routes/home.tsx"),
    route("login", "routes/login.tsx"),
    route("projects", "routes/projects.tsx"),
    route("projects/:projectId", "routes/projects/[projectId].tsx"),
    route("admin", "routes/admin.tsx"),
    route("admin/create-project", "routes/admin/create-project.tsx"),
    route("admin/create-organization", "routes/admin/create-organization.tsx"),
    route("refused", "routes/refused.tsx")
] satisfies RouteConfig;
