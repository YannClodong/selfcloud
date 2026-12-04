import { client, type Organization } from "~/services/api";
import { useEffect, useState } from "react";

export default function OrganizationsTab() {
    const [organizations, setOrganizations] = useState<Organization[]>([]);
    
    useEffect(() => {
        client.listOrganizations().then(setOrganizations).catch(console.error);
    }, []);

    return (
        <div>
            {organizations.map(org => (
                <div key={org.id}>{org.name}</div>
            ))}
        </div>
    )
}