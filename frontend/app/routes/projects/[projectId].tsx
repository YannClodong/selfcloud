import type { Resource, Project } from '../../services/api.client';
import { useState } from 'react';

export function ResourceRow({ resource }: { resource: Resource }) {
    return (
        <tr>
            <td>{resource.id}</td>
            <td>{resource.name}</td>
            <td>{resource.type}</td>
        </tr>
    );
}

export default function Project(projectI: string) {
    const [project, setProject] = useState<Project | null>(null);
    const [resources, setResources] = useState<Resource[]>([]);

    return (
        <>
            <h1>Project: {project?.name ?? 'loading...'}</h1>
            <h2>Resources</h2>
            <table>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>Name</th>
                        <th>Type</th>
                    </tr>
                </thead>
                <tbody>
                    {resources.map((resource) => (
                        <ResourceRow key={resource.id} resource={resource} />
                    ))}
                </tbody>
            </table>
        </>
    );
}