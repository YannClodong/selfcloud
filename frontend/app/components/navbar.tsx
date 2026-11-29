import { useEffect, useState } from "react";
import { useProjectContext } from "../state/project.context";
import ProjectDropdown from "./project_dropdown";
import { client, type Project } from "~/services/api";
import { IfHasScopes } from "~/state/auth.context";

type NavbarItem = {
  label: string;
  href: string;
  scopes?: string[];
};

type NavbarProps = {
};

const navbarItems: NavbarItem[] = [
  { label: "Home", href: "/" },
  { label: "About", href: "/about" },
  { label: "Admin", href: "/admin", scopes: ["selfcloud:admin"] }
];

function NavbarItemComponent({ item }: { item: NavbarItem }) {
  const result = (
    <a href={item.href}>
      {item.label}
    </a>
  );

  if (item.scopes && item.scopes.length > 0) {
    return (
      <IfHasScopes scopes={item.scopes}>
        {result}
      </IfHasScopes>
    )
  }

  return result;
}

export default function Navbar(props: NavbarProps) {
  const {
    currentProject,
    setCurrentProject
  } = useProjectContext();
  
  const [projects, setProjects] = useState<Project[]>([]);
  
  useEffect(() => {
    client.listProjects().then(setProjects).catch(console.error);
  }, []);

  return (
    <div className="flex items-center h-13 bg-gray-900">
      <nav>
        {navbarItems.map((item) => (
          <NavbarItemComponent key={item.href} item={item} />
        ))}
        <div className="flex-1 space"></div>
        <ProjectDropdown projects={projects} onChange={(projectId) => {
          const project = projects.find(p => p.id === projectId);
          if (project) {
            setCurrentProject(project);
          }
        }} />
      </nav>
    </div>
  );
}