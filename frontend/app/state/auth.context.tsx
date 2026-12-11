import { createContext, useContext, useEffect, useState } from "react";
import { ConfigContext } from "./config.context";
import { useNavigate, type NavigateFunction } from "react-router";
import type { Session } from "~/services/api.generated";


type GrantRequests = {
    [scope: string]: number
}

function validateGrantRequests(grantRequests: GrantRequests): boolean {
    if (typeof (grantRequests) !== "object") return false;
    if (Object.keys(grantRequests).some(key => typeof (key) !== "string")) return false;
    if (Object.values(grantRequests).some(value => typeof (value) !== "number")) return false;
    return true;
}

async function setGrantRequest(scopes: string[]) {
    let grantRequests: GrantRequests = getGrantRequests();

    for (const scope of scopes) {
        if (!grantRequests[scope]) {
            grantRequests[scope] = Date.now();
        }
    }

    localStorage.setItem("grantRequests", JSON.stringify(grantRequests));
}

function getGrantRequests(): GrantRequests {
    try {
        let result: GrantRequests = JSON.parse(localStorage.getItem("grantRequests") || "{}")
        if (!validateGrantRequests(result)) {
            return {};
        }
        const now = Date.now();
        result = Object.fromEntries(Object.entries(result).filter(([_, date]) => now - date < 1000))
        return result
    } catch {
        return {};
    }
}

export class Auth {
    private isLogin: boolean;
    private apiBaseUrl: string;

    constructor(apiBaseUrl: string, navigateFunction: NavigateFunction) {
        this.apiBaseUrl = apiBaseUrl;
        this.isLogin = false;
    }

    async login(returnsTo: string, scopes: string[]) {
        if (this.isLogin) return;
        this.isLogin = true;
        const pastGrantRequests = getGrantRequests();
        scopes = scopes.filter(scope => !pastGrantRequests[scope]);


        const apiUrl = new URL(this.apiBaseUrl);
        if (!apiUrl) {
            throw new Error("Invalid API base URL");
        }

        let path = apiUrl.pathname;
        if (path.endsWith("/")) {
            path = path.slice(0, -1);
        }
        apiUrl.pathname = path + "/api/login";

        apiUrl.searchParams.set("return_to", returnsTo);

        apiUrl.searchParams.set("scopes", scopes.join(","));

        await setGrantRequest(scopes);
        document.location.href = apiUrl.toString();
    }
}

async function loadSession(): Promise<Session | null> {
    const sessionCookie = await cookieStore.get("session");
    if (!sessionCookie) {
        return null;
    }
    const sessionString = sessionCookie.value;
    if (sessionString) {
        return JSON.parse(decodeURIComponent(sessionString));
    }
    return null;
}

export function useAuth() {
    const auth = useContext(AuthContext);
    if (!auth) {
        throw new Error("useAuth must be used within an AuthProvider");
    }
    return auth;
}

export const AuthContext = createContext<Auth | null>(null);
export default function AuthProvider({ children }: { children: React.ReactNode }) {
    const config = useContext(ConfigContext);
    const navigate = useNavigate();
    const auth = new Auth(config.apiUrl, navigate)
    return (
        <SessionProvider>
            <AuthContext.Provider value={auth}>
                {children}
            </AuthContext.Provider>
        </SessionProvider>
    );
}

export class SessionState {
    session: Session | null;
    refusedScopes: string[];

    constructor(session: Session | null, refusedScopes: string[]) {
        this.session = session;
        this.refusedScopes = refusedScopes;
    }

    hasScopes(scopes: string[]): boolean {
        if (!this.session) return false;
        if (!this.session.scopes) return false;
        return scopes.every(scope => this.session!.scopes.includes(scope));
    }

    hasRefusedScopes(scopes: string[]): boolean {
        return scopes.every(scope => this.refusedScopes.includes(scope));
    }
}


export function hasScopes(session: Session | null, scopes: string[]): boolean {
    if (!session) return false;
    if (!session.scopes) return false;
    return scopes.every(scope => session.scopes.includes(scope));
}

export function useSession() {
    return useContext(SessionContext);
}

export const SessionContext = createContext<SessionState | null>(null);
export function SessionProvider({ children }: { children: React.ReactNode }) {
    const [session, setSession] = useState<SessionState | null>(null);
    useEffect(() => {
        async function fetchSession() {
            let session: Session | null = null;
            
            await Promise.all([
                loadSession().then(s => session = s),
            ])
            let refusedScopes: string[] = Object.keys(getGrantRequests()).filter(key => !hasScopes(session, [key]));
            

            setSession(new SessionState(session, refusedScopes));
        }
        fetchSession();
    }, []);
    return (
        <SessionContext.Provider value={session}>
            {children}
        </SessionContext.Provider>
    );
}


export function RequireLogin({ children }: { children: React.ReactNode }) {
    const session = useSession();

    if (!session) return null;
    if (!session.session) return (
        <p>Redirecting to login...</p>
    );
    return <>{children}</>;
}

export function RequireScopes({ scopes, optionals, children }: { scopes: string[], optionals?: string[], children: React.ReactNode }) {
    const session = useSession();
    const auth = useContext(AuthContext);
    const navigate = useNavigate();

    useEffect(() => {
        if (!session) return
        if (session.hasRefusedScopes(scopes)) {
            navigate('/refused');
        }
        else if (!hasScopes(session.session, scopes.concat(optionals ?? []))) {
            let requestsScopes = scopes.concat(optionals ?? []).concat(session!.session?.scopes ?? []).filter((v, i, a) => a.indexOf(v) === i);
            auth?.login(window.location.href, requestsScopes);
        }
    }, [session, scopes]);

    if (!session) return null;
    if (session.hasRefusedScopes(scopes)) return (
        <p>Redirecting to refused page...</p>
    );

    if (!hasScopes(session.session, scopes)) return (
        <p>Redirecting to login...</p>
    );
    return <>{children}</>;
}

export function IfHasScopes({ scopes, children }: { scopes: string[], children: React.ReactNode }) {
    const session = useSession();
    if (!session) return null;
    if (session.hasRefusedScopes(scopes)) return null;
    if (!hasScopes(session.session, scopes)) return null;
    return <>{children}</>;
}

export function IfLoggedIn({ children }: { children: React.ReactNode }) {
    const session = useSession();

    if (!session) return null;
    if (!session.session) return null;
    return <>{children}</>;
}