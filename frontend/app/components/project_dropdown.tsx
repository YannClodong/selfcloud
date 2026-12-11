import type { Project } from "~/services/api.generated";
import { useCurrentProject } from "../state/project.context";

export type ProjectDropdownProps = {
  projects: Project[] | undefined
  onChange: (projectId: string) => void
}
export default function ProjectDropdown({ projects, onChange }: ProjectDropdownProps) {
  const currentProject = useCurrentProject();

  if (!projects || projects.length === 0) {
    return null;
  }

  return (
    <select value={currentProject?.id} onChange={(e) => onChange(e.target.value)}>
      {projects.map((project) => (
        <option key={project.id} value={project.id}>
          {project.name}
        </option>
      ))}
    </select>
  )
}