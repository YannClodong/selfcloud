
export default function Container({ children, solid = true, className }: { children: React.ReactNode, solid?: boolean, className?: string }) {
    return (
        <div className={`container ${solid ? "bg-(--color-surface)" : ""} ${className ?? ""}`}>
            {children}
        </div>
    )
}