import Scaffold from "~/components/scaffold";
import Tabs from "~/components/tabs";
import { RequireScopes } from "~/state/auth.context";
import { PROJECT_SCOPE, USER_SCOPE } from "~/scopes";
import AdminProjectTabs from "./admin_project_tabs";
import { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router";
import { client, type GetProjectUsersResult } from "~/services/api";
import Loading from "~/components/loading";
import ResourceList, { type ResourceListItem } from "~/components/resource_list";


async function unhabilitateUserFromProject(projectId: string, userId: string) {
    await client.removeUserFromProject({
        path: {
            projectId: projectId,
            userId: userId
        }
    }).catch(console.error);
}

export default function AdminProjectUsers() {
    const { projectId } = useParams();

    const navigate = useNavigate();
    if (!projectId) {
        navigate("/admin/projects");
        return null;
    }

    const [loading, setLoading] = useState(false);
    const [users, setUsers] = useState<GetProjectUsersResult>([]);

    const { Tabs: projectAdminTabs, UserTab: { id: UserTabId } } = AdminProjectTabs(projectId);

    useEffect(() => {
        setLoading(true);
        client.getProjectUsers({
            path: {
                projectId: projectId
            }
        }).then(res => {
            setUsers(res);
            setLoading(false);
        });
    }, [projectId]);


    return (
        <RequireScopes scopes={[PROJECT_SCOPE, USER_SCOPE]}>
            <Scaffold>
                <Tabs elements={projectAdminTabs} actual={UserTabId}>
                    <h1>Users</h1>

                    {loading && <Loading />}
                    {!loading && (
                        <ResourceList
                            resource={users?.map(u => ({ id: u.id, name: u.name } as ResourceListItem)) ?? []}
                            deleteAction={(user) => {
                                if (!projectId) return;
                                unhabilitateUserFromProject(projectId, user).then(() => {
                                    setUsers(prev => prev.filter(u => u.id !== user));
                                });
                            }}
                            className="w-full"
                        />
                    )}
                    <button onClick={() => navigate("./add")}>Add User</button>
                </Tabs>
            </Scaffold>
        </RequireScopes>
    )
}