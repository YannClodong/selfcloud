import { useEffect, useState } from "react";
import { client, type Project } from "~/services/api";

export default function ProjectsTab() {
    const [projects, setProjects] = useState<Project[]>([]);
    
    useEffect(() => {
        client.listProjects({ query: { all: true } }).then(setProjects).catch(console.error);
    }, []);

    return (
        <div>
            {projects.map(project => (
                <div key={project.id}>{project.name}</div>
            ))}
        </div>
    )
}
