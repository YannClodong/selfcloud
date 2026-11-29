import type { AxiosInstance } from "axios";

type OidcWellKnown = {
    issuer: string;
    authorization_endpoint: string;
    token_endpoint: string;
};

export type ResponseToken = {
    access_token: string;
    id_token: string;
    refresh_token?: string;
    refresh_token_expires_in?: number;
    expires_in: number;
};

export type OidcTokens = ResponseToken & {
    refresh_token_expires_at?: number;
    access_token_expires_at?: number;
}

export function isTokenExpired(tokens: OidcTokens): boolean {
    if (!tokens.access_token_expires_at) return true;
    return Date.now() >= tokens.access_token_expires_at;
}

export function isRefreshTokenExpired(tokens: OidcTokens): boolean {
    if (!tokens.refresh_token_expires_at) return true;
    return Date.now() >= tokens.refresh_token_expires_at;
}


export default class OidcClient{
    private oidcWellKnown?: OidcWellKnown;
    private axiosClient: AxiosInstance;
    private issuer: string;
    private clientId: string;
    private redirectUrl: string;

    constructor(axiosClient: AxiosInstance, issuer: string, clientId: string, redirectUrl: string) {
        this.axiosClient = axiosClient;
        this.issuer = issuer;
        this.clientId = clientId;
        this.redirectUrl = redirectUrl;
    }

    async init() {
        const response = await this.axiosClient.get(`${this.issuer}/.well-known/openid-configuration`);
        this.oidcWellKnown = response.data;
    }

    async generateLoginUrl(returnTo: string, scopes: string[]): Promise<string> {
        if (!this.oidcWellKnown) {
            await this.init();
        }
        const url = new URL(this.redirectUrl);
        url.searchParams.set("return_to", returnTo);
        
        const loginUrl = new URL(this.oidcWellKnown!.authorization_endpoint);
        loginUrl.searchParams.set("client_id", this.clientId);
        loginUrl.searchParams.set("redirect_uri", this.redirectUrl);
        loginUrl.searchParams.set("response_type", "code");
        loginUrl.searchParams.set("scope", ["openid", ...scopes].join(" "));
        return loginUrl.toString();
    }

    async getTokens(code: string, state: string): Promise<OidcTokens> {
        if (!this.oidcWellKnown) {
            await this.init();
        }
        const response = await this.axiosClient.post<ResponseToken>(this.oidcWellKnown!.token_endpoint, new URLSearchParams({
            grant_type: "authorization_code",
            code,
            redirect_uri: this.redirectUrl,
            client_id: this.clientId
        }), {
            headers: {
                "Content-Type": "application/x-www-form-urlencoded"
            }
        });

        const result = response.data as OidcTokens;
        if (result.refresh_token_expires_in) {
            result.refresh_token_expires_at = Date.now() + result.refresh_token_expires_in * 1000;
        }
        if (result.expires_in) {
            result.access_token_expires_at = Date.now() + result.expires_in * 1000;
        }

        return result;
    }

    async refreshTokens(refreshToken: string): Promise<ResponseToken> {
        if (!this.oidcWellKnown) {
            await this.init();
        }
        const response = await this.axiosClient.post<ResponseToken>(this.oidcWellKnown!.token_endpoint, new URLSearchParams({
            grant_type: "refresh_token",
            refresh_token: refreshToken,
            client_id: this.clientId
        }), {
            headers: {
                "Content-Type": "application/x-www-form-urlencoded"
            }
        });

        return response.data;
    }
}