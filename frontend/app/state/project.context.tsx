import { createContext, useState, useContext } from "react";
import type { Project } from "~/services/api.generated";

export type ProjectState = {
    currentProject: Project | null
    setCurrentProject: (project: Project | null) => void
}

export function useProjectContext() {
    const context = useContext(ProjectContext);
    if (!context) {
        throw new Error("useProjectContext must be used within a ProjectProvider");
    }
    return context;
}

export function useCurrentProject() {
    const { currentProject } = useProjectContext();
    return currentProject;
}

export const ProjectContext = createContext<ProjectState | null>(null);
export function ProjectProvider({ children }: { children: React.ReactNode }) {
    const [currentProject, setCurrentProject] = useState<Project | null>(null);
    
    return (
        <ProjectContext.Provider value={{
            currentProject,
            setCurrentProject
        }}>
            {children}
        </ProjectContext.Provider>
    );
}