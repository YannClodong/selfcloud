import Scaffold from "~/components/scaffold";
import { RequireScopes } from "~/state/auth.context";
import { useState } from "react";
import adminTabs from "./tabs";
import Button from "~/components/button";
import Tabs from "~/components/tabs";
import { client, type Project } from "~/services/api";
import { useEffect } from "react";
import Container from "~/components/container";
import { useNavigate } from "react-router";
import ResourceList from "~/components/resource_list";

export default function AdminProjects() {
    const navigate = useNavigate();
    const [projects, setProjects] = useState<Project[]>([]);

    useEffect(() => {
        client.listProjects({ query: { all: true } }).then(setProjects).catch(console.error);
    }, []);

    const handleDeleteProject = async (id: string) => {
        await client.deleteProject({ path: { projectId: id } }).catch(console.error);
        setProjects(prev => prev.filter(project => project.id !== id));
    };

    return (
        <RequireScopes scopes={["selfcloud:projects"]} optionals={["selfcloud:organizations"]}>
            <Scaffold noContainer={true}>
                <Container solid={false}>
                    <Tabs elements={adminTabs} actual="projects">
                        <h1>Admin Projects</h1>
                        <ResourceList
                            resource={projects.map(project => ({ id: project.id, name: project.name }))}
                            deleteAction={handleDeleteProject}
                            clickAction={(id) => {
                                navigate(`./${id}`);
                            }}
                            className="w-full"
                        />
                        <Button text="Create Project" onClick={() => {
                            navigate("create")
                        }} />
                    </Tabs>
                </Container>
            </Scaffold>
        </RequireScopes>
    );
}