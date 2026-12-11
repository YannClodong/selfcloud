import { useState, type JSX } from "react"
import { useNavigate, useNavigation } from "react-router";
import { useSession } from "~/state/auth.context";

export type TabElement = {
    id: string;
    label: string;
    requiredScopes?: string[];
    path: string;
}

export default function Tabs({ elements, children, className, actual }: { elements: TabElement[], children?: React.ReactNode, className?: string, actual?: string }) {
    const navigation = useNavigation();
    const session = useSession()


    return (
        <div className={`tabs-container ${className ?? ""}`}>
            <div className="tabs-header">
                {elements.map((element, index) => {
                    const hasAccess = element.requiredScopes?.every(scope => session?.session?.scopes.includes(scope) ?? false) ?? true
                    return (
                        <a key={index} href={element.path} className={`tab-button ${!hasAccess ? 'disabled' : ''} ${actual === element.id ? 'active' : ''}`} aria-disabled={!hasAccess}>
                            {element.label}
                        </a>
                    )
                })}
            </div>
            <div className="tabs-content">
                {children}
            </div>
        </div>
    )
}