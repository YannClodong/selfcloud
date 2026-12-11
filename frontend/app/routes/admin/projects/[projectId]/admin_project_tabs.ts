import type { TabElement } from "~/components/tabs";

export default function adminProjectTabs(id: string) {
    const overviewTab: TabElement = {
        id: "overview",
        label: "Overview",
        path: `/admin/projects/${id}`,
        requiredScopes: ["selfcloud:projects"]
    }
    const userTab: TabElement = {
        id: "users",
        label: "Users",
        path: `/admin/projects/${id}/users`,
        requiredScopes: ["selfcloud:projects", "selfcloud:users"]
    }
    return {
        OverviewTab: overviewTab,
        UserTab: userTab,
        Tabs: [
            overviewTab,
            userTab,
        ]
    }
}

