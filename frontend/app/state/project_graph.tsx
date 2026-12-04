import { createContext, useContext } from "react";
import GraphServiceCollection from "~/services/graph_service";

export const ProjectGraphCollectionContext = createContext<GraphServiceCollection | null>(null);
export function useProjectGraph(projectId: string) {
    const context = useContext(ProjectGraphCollectionContext);
    if (!context) {
        throw new Error("ProjectGraphCollectionContext is not provided");
    }
    return context.getProjectService(projectId);
}

export function ProjectGraphServiceCollectionProvider({ children }: { children: React.ReactNode }) {
    const value = new GraphServiceCollection();
    return (
        <ProjectGraphCollectionContext.Provider value={value}>
            {children}
        </ProjectGraphCollectionContext.Provider>
    );
}