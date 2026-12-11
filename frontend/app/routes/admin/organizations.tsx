import { RequireScopes } from "~/state/auth.context";
import Scaffold from "~/components/scaffold";
import Tabs from "~/components/tabs";
import adminTabs from "./tabs";
import Button from "~/components/button";
import { client, type Organization } from "~/services/api";
import { useState, useEffect } from "react";
import Container from "~/components/container";
import ResourceList from "~/components/resource_list";

export default function AdminOrganizations() {
    const [organizations, setOrganizations] = useState<Organization[]>([]);
    useEffect(() => {
        client.listOrganizations().then(setOrganizations).catch(console.error);
    }, []);

    return (
        <RequireScopes scopes={["selfcloud:organizations"]}>
            <Scaffold noContainer={true}>
                <Container solid={false}>
                    <Tabs elements={adminTabs} actual="organizations">
                        <h1>Admin Organizations</h1>
                        <ResourceList
                            resource={organizations.map(org => ({ id: org.id, name: org.name }))}
                            clickAction={(id) => {}}
                            className="w-full"
                        />
                    </Tabs>
                </Container>
            </Scaffold>
        </RequireScopes>
    );
}