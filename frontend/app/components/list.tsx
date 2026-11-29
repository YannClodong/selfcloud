

export type ListItem = {
    label: string;
}

export type ListProps<T extends ListItem> = {
    items: T[];
    onClick: (item: T) => void;
};

export default function List<T extends ListItem>({
    items,
    onClick
}: ListProps<T>) {
    return (
        <ul className="">
            {items.map((item, index) => (
                <li 
                    key={index} 
                    onClick={() => onClick(item)}
                    className="border-1 border-solid first:rounded-t-md last:rounded-b-md"
                >{item.label}</li>
            ))}
        </ul>
    );
}