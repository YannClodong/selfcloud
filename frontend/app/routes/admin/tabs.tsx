
const adminTabs = [
    {
        path: "/admin",
        label: "Overview",
        requiredScopes: ["selfcloud:admin"],
    },
    {
        path: "/admin/organizations",
        label: "Organizations",
        requiredScopes: ["selfcloud:organizations"],
    },
    {
        path: "/admin/projects",
        label: "Projects",
        requiredScopes: ["selfcloud:projects"],
    },
    {
        path: "/admin/users",
        label: "Users",
        requiredScopes: ["selfcloud:users"],
    }
];

export default adminTabs;