import { client, type SelfcloudError } from "./api.generated";

client.configure({
  fetch: (input, init) =>
    globalThis.fetch(input, { ...init, credentials: init?.credentials ?? "include" }),
});

export function asApiError(err: any): SelfcloudError | undefined {
  if (err && typeof err === "object" && "code" in err && "error" in err) {
    return err as SelfcloudError;
  }
  return undefined;
}

export * from "./api.generated";
