import type { Route } from "./+types/home";
import { Welcome } from "../welcome/welcome";
import Scaffold from "~/components/scaffold";

export function meta({}: Route.MetaArgs) {
  return [
    { title: "New React Router App" },
    { name: "description", content: "Welcome to React Router!" },
  ];
}

export default function Home() {
  return (
    <Scaffold>
      <h1>Welcome to the Home Page</h1>
    </Scaffold>
  );
}
