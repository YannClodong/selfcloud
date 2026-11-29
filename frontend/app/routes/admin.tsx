import { useNavigate } from "react-router";
import { useState, useEffect } from "react";
import Button from "~/components/button";
import Scaffold from "~/components/scaffold";
import { RequireScopes } from "~/state/auth.context";
import { client } from "~/services/api";
import type { Organization } from "~/services/api";

export default function Admin() {
    const navigate = useNavigate();

    const [organizations, setOrganizations] = useState<Organization[]>([]);

    useEffect(() => {
        client.listOrganizations().then(setOrganizations).catch(console.error);
    }, []);

    return (
        <RequireScopes scopes={["selfcloud:admin"]}>
            <Scaffold>
                <h1>Organizations</h1>
                <ul className="mb-3">
                    {organizations.length === 0 ? (
                        <li>No organizations found</li>
                    ) : (
                        organizations.map(org => (
                            <li key={org.id}>{org.name}</li>
                        ))
                    )}
                </ul>

                <Button
                    text="Create Project"
                    onClick={() => {
                        navigate("create-project");
                    }}
                >
                </Button>
                <Button
                    text="Create Organization"
                    onClick={() => {
                        navigate("create-organization");
                    }}
                >
                </Button>
            </Scaffold>
        </RequireScopes>
    );
}