import Navbar from "./navbar";

type ScaffoldProps = {
    children: React.ReactNode
    toolbar?: React.ReactNode
};

export default function Scaffold(props: ScaffoldProps) {
  return (
    <>
        <header>
            <Navbar />
        </header>
        <main className="w-full flex">
            {props.toolbar && (
                <div className="toolbar">
                    {props.toolbar}
                </div>
            )}
            <div className="page flex flex-col">
                {props.children}
            </div>
        </main>
    </>
  );
}