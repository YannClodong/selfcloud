export type ResourceListItem = {
    id: string
    name: string
}

export default function ResourceList({ resource, deleteAction, clickAction, className }: {
    resource: ResourceListItem[],
    deleteAction?: (id: string) => void,
    clickAction?: (id: string) => void,
    className?: string
}) {
    return (
        <ul className={`resource-list ${className ?? ""}`}>
            {resource.map((res) => (
                <li key={res.id} className={clickAction ? "clickable" : ""} onClick={() => clickAction?.(res.id)}>
                    {res.name} {deleteAction && <button className="delete" onClick={() => deleteAction(res.id)}>X</button>}
                </li>
            ))}
        </ul>
    )
}
