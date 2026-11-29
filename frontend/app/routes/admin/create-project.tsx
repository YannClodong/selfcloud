import Scaffold from "~/components/scaffold";
import { useState } from "react";
import { client } from "~/services/api";
import { useNavigate } from "react-router";
import { RequireScopes } from "~/state/auth.context";

export default function CreateProject() {
    const navigate = useNavigate();
    const [projectName, setProjectName] = useState("");
    const [projectDescription, setProjectDescription] = useState("");

    function onSave() {
        client.createProject({
            body: {
                name: projectName,
                description: projectDescription
            },
        }).then(() => navigate("/admin")).catch(console.error);
    }

    return (
        <RequireScopes scopes={["selfcloud:projects"]}>
            <Scaffold>
                <h1>Create Project</h1>
                <form onSubmit={(ev) => { ev.preventDefault(); onSave(); }}>
                    <label>
                        Project Name:
                        <input type="text" name="projectName" onChange={(ev) => setProjectName(ev.target.value)} />
                    </label>
                    <label>
                        Project Description:
                        <textarea name="projectDescription" onChange={(ev) => setProjectDescription(ev.target.value)}></textarea>
                    </label>
                    <button type="submit">Create Project</button>
                </form>
            </Scaffold>
        </RequireScopes>
    )
}