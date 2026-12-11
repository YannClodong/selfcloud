import type { TabElement } from "~/components/tabs"

export default function projectTabs(projectId: string) {
    const graphTab: TabElement = {
        id: "graph",
        label: "Graph",
        path: `/projects/${projectId}/graph`,
    }
    return {
        Graph: graphTab,
        Tabs: [graphTab]
    }
}