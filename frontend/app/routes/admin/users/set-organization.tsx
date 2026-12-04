import { useState, useEffect } from "react";
import { useNavigate } from "react-router";
import { OrganizationFieldComponent } from "~/components/fields/organization_field";
import UserFieldComponent from "~/components/fields/user_field";
import Scaffold from "~/components/scaffold";
import { client } from "~/services/api";
import type { User, Organization } from "~/services/api";
import { RequireScopes } from "~/state/auth.context";


export default function AssignUserOrganization() {
    const [user, setUser] = useState<User | undefined>();
    const [organization, setOrganization] = useState<Organization | undefined>();
    const [userError, setUserError] = useState("");
    const [organizationError, setOrganizationError] = useState("");
    const navigate = useNavigate();

    async function submitForm(e: React.SubmitEvent) {
        e.preventDefault();

        if (!user) {
            setUserError("User is required");
        }
        if (!organization) {
            setOrganizationError("Organization is required");
        }
        if (!user || !organization) {
            return;
        }

        setUserError("");
        setOrganizationError("");
        client.setUserOrganization({
            body: {
                organization: organization!.id,
            },
            path: {
                userId: user!.id
            }
        }).then(() => navigate("/admin")).catch(console.error);
    }

    return (
        <RequireScopes scopes={["selfcloud:users", "selfcloud:organizations"]}>
            <Scaffold>
                <h1>Assign User to Organization</h1>
                <form onSubmit={submitForm}>
                    <UserFieldComponent
                        userId={user?.id ?? ""}
                        onChange={(user) => setUser(user)}
                        error={userError} />
                    <OrganizationFieldComponent
                        organizationId={organization?.id}
                        onChange={(organization) => setOrganization(organization)}
                        error={organizationError} />
                    <button type="submit">Assign</button>
                </form>
            </Scaffold>
        </RequireScopes>
    );
}