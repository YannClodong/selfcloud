import Scaffold from "~/components/scaffold";
import { RequireScopes } from "~/state/auth.context";
import { PROJECT_SCOPE, USER_SCOPE } from "~/scopes";
import HabilitateUserToProjectForm from "~/components/forms/habilitate_user_to_project";
import { useNavigate, useParams } from "react-router";

export default function AdminProjectAddUser() {
    const { projectId } = useParams();
    const navigate = useNavigate();

    return (
        <RequireScopes scopes={[PROJECT_SCOPE, USER_SCOPE]}>    
            <Scaffold>
                <h1>Add User to Project</h1>
                <HabilitateUserToProjectForm
                    projectId={projectId}
                    onSuccess={() => {
                        navigate(`/admin/projects/${projectId}/users`);
                    }}
                />
            </Scaffold>
        </RequireScopes>
    )
}