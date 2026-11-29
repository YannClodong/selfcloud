import { useState, useEffect } from "react";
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
    return (
        <RequireLogin>
            <Scaffold>
                <h1>Your Projects</h1>
                <ProjectList {...props} />
            </Scaffold>
        </RequireLogin> 
    )
}