import { useState, type JSX } from "react"
import { useSession } from "~/state/auth.context";

export type TabElement = {
    label: string;
    requiredScopes?: string[];
    path: string;
}

export default function Tabs({ elements, children, className }: { elements: TabElement[], children?: React.ReactNode, className?: string }) {
    const session = useSession()

    return (
        <div className={`tabs-container ${className ?? ""}`}>
            <a className="tabs-header">
                {elements.map((element, index) => {
                    const hasAccess = element.requiredScopes?.every(scope => session?.session?.scopes.includes(scope) ?? false) ?? true
                    return (
                        <a key={index} href={element.path} className={`tab-button ${!hasAccess ? 'disabled' : ''}`} aria-disabled={!hasAccess}>
                            {element.label}
                        </a>
                    )
                })}
            </a>
            <div className="tabs-content">
                {children}
            </div>
        </div>
    )
}