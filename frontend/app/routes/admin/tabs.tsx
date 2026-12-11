import type { TabElement } from "~/components/tabs";

const adminTabs: TabElement[] = [
    {
        id: "overview",
        path: "/admin",
        label: "Overview",
        requiredScopes: ["selfcloud:admin"],
    },
    {
        id: "organizations",
        path: "/admin/organizations",
        label: "Organizations",
        requiredScopes: ["selfcloud:organizations"],
    },
    {
        id: "projects",
        path: "/admin/projects",
        label: "Projects",
        requiredScopes: ["selfcloud:projects"],
    },
    {
        id: "users",
        path: "/admin/users",
        label: "Users",
        requiredScopes: ["selfcloud:users"],
    }
];

export default adminTabs;