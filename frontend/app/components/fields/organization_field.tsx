import { useState, useEffect } from "react";
import { client } from "~/services/api";
import type { Organization } from "~/services/api";

export function OrganizationFieldComponent({ organizationId, onChange, error }: { organizationId?: string; onChange: (value?: Organization) => void, error?: string }) {
    const [inputValue, setInputValue] = useState<string | undefined>(organizationId ? undefined : "");
    const [suggestions, setSuggestions] = useState<Organization[]>([]);

    useEffect(() => {
        client.listOrganizations({
            query: {
                q: inputValue
            }
        }).then((response) => {
            setSuggestions(response);
        }).catch(console.error);
    }, [inputValue]);

    useEffect(() => {
        if (organizationId) {
            client.getOrganizationById({ path: { orgId: organizationId } })
                .then((response) => {
                    setInputValue(response.name);
                    onChange(response);
                })
                .catch(console.error);
        }
    }, [organizationId]);

    if (inputValue === undefined) {
        return null;
    }

    return (
        <label>
            Organization:
            <input
                list="organization-suggestions"
                value={inputValue}
                onChange={(e) => {
                    setInputValue(e.target.value);
                    onChange(suggestions.find(s => s.name === e.target.value));
                }}
            />
            <datalist id="organization-suggestions">
                {suggestions.map((suggestion, index) => (
                    <option key={suggestion.id} value={suggestion.name} />
                ))}
            </datalist>
            {error && <p style={{ color: "red" }}>{error}</p>}
        </label>
    );
}