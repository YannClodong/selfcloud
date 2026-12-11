import Container from "~/components/container";
import Scaffold from "~/components/scaffold";
import Tabs from "~/components/tabs";
import { useParams } from "react-router";
import adminProjectTabs from "./[projectId]/admin_project_tabs";

export default function AdminProject() {
    const { projectId } = useParams();
    if (!projectId) {
        return null;
    }

    const { Tabs: tabs, OverviewTab: { id: overviewId } } = adminProjectTabs(projectId);

    return (
        <Scaffold>
            <Tabs elements={tabs} actual={overviewId}>
                <h1>Project Overview</h1>
            </Tabs>
        </Scaffold>
    )
}