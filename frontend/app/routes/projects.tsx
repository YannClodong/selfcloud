import { useState, useEffect } from "react";
import { useNavigate } from "react-router";
import ResourceList from "~/components/resource_list";
import Scaffold from "~/components/scaffold";
import { client, type ListProjectsResult } from "~/services/api";
import { RequireLogin } from "~/state/auth.context";


export type ProjectPageProps = {
    projectId: string
};


function ProjectList(props: ProjectPageProps) {
    const [projects, setProjects] = useState<ListProjectsResult | null>(null);
    useEffect(() => {
        client.listProjects().then(setProjects).catch(console.error);
    }, [props.projectId]);

    if (!projects) {
        return <p>Projects Loading...</p>;
    }

    return (
        <ul>
            {projects.map((project) => (
                <li key={project.id}>{project.name}</li>
            ))}
        </ul>
    );
}

export default function ProjectPage(props: ProjectPageProps) {
    const navigate = useNavigate();

    const [projects, setProjects] = useState<ListProjectsResult | null>(null);
    useEffect(() => {
        client.listProjects().then(setProjects).catch(console.error);
    }, []);

    return (
        <RequireLogin>
            <Scaffold>
                <h1>Your Projects</h1>
                <ResourceList
                    resource={projects?.map(project => ({ id: project.id, name: project.name })) ?? []}
                    clickAction={(project) => {
                        navigate(`/projects/${project}/graph`);
                    }}
                />
            </Scaffold>
        </RequireLogin> 
    )
}