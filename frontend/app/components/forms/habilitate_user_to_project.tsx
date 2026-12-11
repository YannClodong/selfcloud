import ProjectField from "../fields/project_field";
import { useState } from "react";
import UserField from "../fields/user_field";
import { ApiError, client } from "~/services/api";

export default function HabilitateUserToProjectForm({ projectId, onSuccess, projectReadonly = false, userReadonly = false }: { projectId?: string, onSuccess?: () => void, projectReadonly?: boolean, userReadonly?: boolean }) {
    const [projectIdState, setProjectId] = useState<string | undefined>(projectId);
    const [projectError, setProjectError] = useState<string | undefined>(undefined);

    const [userId, setUserId] = useState<string | undefined>(undefined);
    const [userError, setUserError] = useState<string | undefined>(undefined);

    async function handleSubmit(event: React.FormEvent) {
        event.preventDefault();
        
        let anyError = false;
        if (!projectIdState) {
            setProjectError("Project is required");
            anyError = true;
        }
        if (!userId) {
            setUserError("User is required");
            anyError = true;
        }
        if (anyError) {
            return;
        }

        await client.addUserToProject({
            path: {
                projectId: projectIdState!,
            },
            body: {
                id: userId!
            }
        }).then(() => {
            onSuccess?.();
        }).catch(err => {
            if (err instanceof ApiError && err.status === 409) {
                console.log("Habilitation already exists");
                onSuccess?.();
            } else {
                console.error(err);
            }
        });
    }

    return (
        <form onSubmit={handleSubmit}>
            <ProjectField
                projectId={projectIdState}
                onChange={(value) => setProjectId(value?.id ?? undefined)}
                readOnly={projectReadonly}
                error={projectError}
            />

            <UserField
                userId={userId}
                onChange={(value) => setUserId(value?.id ?? undefined)}
                readOnly={userReadonly}
                error={userError}
            />

            <button type="submit">Submit</button>
        </form>
    );
}