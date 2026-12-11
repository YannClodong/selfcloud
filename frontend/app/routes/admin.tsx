import { useNavigate } from "react-router";
import { useState, useEffect } from "react";
import Button from "~/components/button";
import Container from "~/components/container";
import Scaffold from "~/components/scaffold";
import { IfHasScopes, RequireScopes } from "~/state/auth.context";
import { client } from "~/services/api";
import type { Organization, Project } from "~/services/api";
import Tabs from "~/components/tabs";
import UsersTab from "~/components/admin_page/users_tab";
import ProjectsTab from "~/components/admin_page/projects_tab";
import OrganizationsTab from "~/components/admin_page/organizations_tab";
import adminTabs from "./admin/tabs";

export default function Admin() {
    const navigate = useNavigate();

    const [organizations, setOrganizations] = useState<Organization[]>([]);
    const [projects, setProjects] = useState<Project[]>([]);

    useEffect(() => {
        client.listOrganizations().then(setOrganizations).catch(console.error);
        client.listProjects().then(setProjects).catch(console.error);
    }, []);

    return (
        <RequireScopes scopes={["selfcloud:admin"]} optionals={["selfcloud:organizations", "selfcloud:users", "selfcloud:projects"]}>
            <Scaffold noContainer={true}>
                <Container solid={false}>
                    <Tabs elements={adminTabs} actual="overview">
                        <h1>Admin Overview</h1>
                    </Tabs>
                </Container>
            </Scaffold>
        </RequireScopes>
    );
}