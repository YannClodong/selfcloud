import Scaffold from "~/components/scaffold";
import { useState } from "react";
import { client } from "~/services/api";
import { useNavigate } from "react-router";
import { RequireScopes } from "~/state/auth.context";
export default function CreateOrganization() {
    const navigate = useNavigate();
    const [organizationName, setOrganizationName] = useState("");
    const [organizationDescription, setOrganizationDescription] = useState("");

    function onSave() {
        client.createOrganization({
            body: {
                name: organizationName,
                description: organizationDescription
            },
        }).then(() => navigate("/admin")).catch(console.error);
    }

    return (
        <RequireScopes scopes={["selfcloud:organizations"]}>
            <Scaffold>
            <h1>Create Organization</h1>
            <form onSubmit={(ev) => { ev.preventDefault(); onSave(); }}>
                <label>
                    Organization Name:
                    <input type="text" name="organizationName" onChange={(ev) => setOrganizationName(ev.target.value)} />
                </label>
                <label>
                    Organization Description:
                    <textarea name="organizationDescription" onChange={(ev) => setOrganizationDescription(ev.target.value)}></textarea>
                </label>
                <button type="submit">Create Organization</button>
            </form>
        </Scaffold>
        </RequireScopes>
    );
}