import Button from "~/components/button";
import { useNavigate } from "react-router";
import Scaffold from "~/components/scaffold";
import Tabs from "~/components/tabs";
import { RequireScopes } from "~/state/auth.context";
import adminTabs from "~/routes/admin/tabs";
import Container from "~/components/container";

export default function AdminUsers() {

    const navigate = useNavigate();
    return (
        <RequireScopes scopes={["selfcloud:users"]} optionals={["selfcloud:organizations"]}>
            <Scaffold noContainer={true}>
                <Container solid={false}>
                    <Tabs
                        elements={adminTabs}
                        actual="users"
                    >
                    Users Tab
                    <Button text="Set user organization" onClick={() => {
                        navigate("/admin/set-user-organization");
                    }} />
                    </Tabs>
                </Container>
            </Scaffold>
        </RequireScopes>
    )
}