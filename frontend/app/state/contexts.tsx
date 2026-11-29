import type { JSX } from "react/jsx-runtime";

export type ProviderType = ({ children }: { children: React.ReactNode }) => JSX.Element;

export default function ChainProviders({ children, providers }: { children: React.ReactNode, providers: ProviderType[] }) {
    return providers.reduce((acc, Provider) => {
        return <Provider>{acc}</Provider>;
    }, children);
}