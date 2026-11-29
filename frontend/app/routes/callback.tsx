import { useEffect, useContext } from "react";
import { ConfigContext } from "../state/config.context";
import OidcClient from "../utils/oidc";

async function handleCallback(oidcClient: OidcClient, code: string, state: string, returnTo: string) {
    const tokens = await oidcClient.getTokens(code, state);
    return { tokens, returnTo: returnTo };
}

export default function Callback() {
    const config = useContext(ConfigContext);

    const url = new URL(window.location.href);
    const return_to = url.searchParams.get("return_to");
    const code = url.searchParams.get("code");
    const state = url.searchParams.get("state");

    if (!code || !state) {
        throw new Error("Missing code or state in callback URL");
    }

    useEffect(() => {
        handleCallback(config.oidcClient, code, state, return_to ?? "/").then(({ tokens, returnTo }) => {
            
            window.location.href = returnTo;
        }).catch((error) => {
            console.error("Error handling callback:", error);
        });
    }, []);

    return (<div>Processing callback...</div>);
}