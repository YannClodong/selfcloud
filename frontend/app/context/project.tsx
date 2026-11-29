import { createContext, useState } from "react";


export type ProjectContextType = {
  project: string | null
  setProject: (project: string | null) => void
}
export const ProjectContext = createContext<ProjectContextType | null>(null)

export default function ProjectContextProvider({ children }: { children: React.ReactNode }) {
  const [project, setProject] = useState<string | null>(null)
  return (
    <ProjectContext.Provider value={{ project, setProject }}>
      {children}
    </ProjectContext.Provider>
  )
}