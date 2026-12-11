import Scaffold from "~/components/scaffold";
import { useState } from "react";
import { ApiError, asApiError, client, type Organization } from "~/services/api";
import { useNavigate } from "react-router";
import { RequireScopes } from "~/state/auth.context";
import { OrganizationFieldComponent } from "~/components/fields/organization_field";

export default function CreateProject() {
    const navigate = useNavigate();
    const [projectName, setProjectName] = useState("");
    const [projectNameError, setProjectNameError] = useState<string | undefined>();

    const [projectDescription, setProjectDescription] = useState("");
    const [projectDescriptionError, setProjectDescriptionError] = useState<string | undefined>();

    const [organization, setOrganization] = useState<Organization | undefined>();
    const [organizationError, setOrganizationError] = useState<string | undefined>();

    function onSave() {
        if (!projectName) {
            setProjectNameError("Project name is required");
            return;
        } else {
            setProjectNameError(undefined);
        }

        if (projectName.length < 3) {
            setProjectNameError("Project name must be at least 3 characters long");
            return;
        } else {
            setProjectNameError(undefined);
        }

        if (!organization) {
            setOrganizationError("Organization is required");
            return;
        } else {
            setOrganizationError(undefined);
        }

        client.createProject({
            body: {
                name: projectName,
                description: projectDescription,
                organizationId: organization.id,
            },
        }).then(() => navigate("/admin/projects")).catch(err => {
            const apiError = asApiError(err);
            const nameError = [];
            if (apiError) {
                for (const reason of apiError.reasons ?? []) {
                    if (reason.type === "duplicate" && reason.field === "name") {
                        nameError.push("Project name already exists");
                    }
                }
            }
            if (nameError.length > 0) {
                setProjectNameError(nameError.join("\n"));
            }
        });
    }

    return (
        <RequireScopes scopes={["selfcloud:projects"]}>
            <Scaffold>
                <h1>Create Project</h1>
                <form onSubmit={(ev) => { ev.preventDefault(); onSave(); }}>
                    <label>
                        Project Name:
                        <input
                            type="text"
                            name="projectName"
                            onChange={(ev) => setProjectName(ev.target.value)}
                        />
                        {projectNameError && <span>{projectNameError}</span>}
                    </label>
                    <label>
                        Project Description:
                        <textarea
                            name="projectDescription"
                            onChange={(ev) => setProjectDescription(ev.target.value)}
                        ></textarea>
                        {projectDescriptionError && <span>{projectDescriptionError}</span>}

                    </label>
                    <OrganizationFieldComponent
                        organizationId={organization?.id}
                        onChange={setOrganization}
                        error={organizationError}
                    />
                    <button type="submit">Create Project</button>
                </form>
            </Scaffold>
        </RequireScopes>
    )
}