import { createContext } from "react";
import axios from "axios";
import OidcClient from "../utils/oidc";

export type Config = {
    apiUrl: string;
    oidcClient: OidcClient;
    notLoggedRedirectUrl: string;
}

function loadConfig(): Config {
    // Load your configuration here
    return {
        apiUrl: import.meta.env.VITE_API_URL,
        oidcClient: new OidcClient(
            axios,
            import.meta.env.VITE_OIDC_ISSUER,
            import.meta.env.VITE_OIDC_CLIENT_ID,
            import.meta.env.VITE_OIDC_REDIRECT_URL
        ),
        notLoggedRedirectUrl: import.meta.env.VITE_NOT_LOGGED_REDIRECT_URL || "/login"
    };
}

export const ConfigContext = createContext<Config>(loadConfig());

export default function ConfigProvider({ children }: { children: React.ReactNode }) {
    return (
        <ConfigContext.Provider value={loadConfig()}>
            {children}
        </ConfigContext.Provider>
    );
}