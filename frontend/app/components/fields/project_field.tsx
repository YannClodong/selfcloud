import { ApiError, client, type Project } from "~/services/api";
import { useEffect, useState } from "react";

export default function ProjectField({ projectId, onChange, error, readOnly = true, admin = false }: { projectId?: string, onChange: (value?: Project) => void, error?: string, readOnly?: boolean, admin?: boolean }) {
    const [loading, setLoading] = useState(false);
    const [inputValue, setInputValue] = useState<string | undefined>(projectId);
    const [suggestions, setSuggestions] = useState<Project[]>([]);

    useEffect(() => {
        if (!projectId) {
            setInputValue("");
            onChange(undefined);
            return
        }
        setLoading(true);
        client.getProjectById({
            path: {
                projectId: projectId,
            }
        }).then((project) => {
            setInputValue(project.name);
            onChange(project);
        }).catch((error) => {
            if (error instanceof ApiError && error.status === 404) {
                setInputValue("");
                onChange(undefined);
            }
        }).finally(() => {
            setLoading(false);
        });
    }, [projectId]);

    useEffect(() => {
        client.listProjects({
            query: {
                all: admin,
                q: inputValue ?? "",
            }
        }).then((projects) => {
            setSuggestions(projects);
        }).catch(console.error);
    }, [inputValue]);

    return (
        <label>
            Project:
            <input
                type="text"
                value={inputValue}
                onChange={(e) => {
                    setInputValue(e.target.value);
                }}
                readOnly={loading || readOnly}
                list="project-suggestions"
            />
            <datalist id="project-suggestions">
                {suggestions.map((project) => (
                    <option key={project.id} value={project.name} />
                ))}
            </datalist>
            {error && <p style={{ color: "red" }}>{error}</p>}
        </label>
    );
}