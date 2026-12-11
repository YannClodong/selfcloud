import { useState, useEffect } from "react";
import { ApiError, client } from "~/services/api";
import type { User } from "~/services/api";


export default function UserField({ userId, onChange, error, readOnly = false }: { userId?: string; onChange: (value?: User) => void, error?: string, readOnly?: boolean }) {
    const [inputValue, setInputValue] = useState<string | undefined>(userId);
    const [suggestions, setSuggestions] = useState<User[]>([]);

    useEffect(() => {
        client.listUsers({
            query: {
                q: inputValue
            }
        }).then((response) => {
            setSuggestions(response);
        }).catch(console.error);
    }, [inputValue]);

    useEffect(() => {
        if (!userId) {
            setInputValue("");
            onChange(undefined);
            return;
        }
        client.getUserById({
            path: {
                userId: userId,
            }
        }).then((response) => {
            setInputValue(response.name);
            onChange(response);
        }).catch(console.error);
    }, [userId]);

    if (inputValue === undefined) {
        return null;
    }

    return (
        <label>
            User:
            <input
                list="user-suggestions"
                value={inputValue}
                onChange={(e) => {
                    setInputValue(e.target.value);
                    onChange(suggestions.find(s => s.name === e.target.value));
                }}
                readOnly={readOnly}
            />
            <datalist id="user-suggestions">
                {suggestions?.map((suggestion, index) => (
                    <option key={suggestion.id} value={suggestion.name} />
                )) ?? []}
            </datalist>
            {error && <p style={{ color: "red" }}>{error}</p>}
        </label>

    );
}