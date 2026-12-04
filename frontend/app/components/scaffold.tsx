import Navbar from "./navbar";
import Container from "./container";

type ScaffoldProps = {
    children: React.ReactNode
    toolbar?: React.ReactNode
    noContainer?: boolean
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
                {props.noContainer ? (
                    props.children
                ) : (
                    <Container>
                        {props.children}
                    </Container>
                )}
            </div>
        </main>
    </>
  );
}