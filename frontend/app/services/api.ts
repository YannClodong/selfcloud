import { client } from "./api.client";

client.configure({
  fetch: (input, init) =>
    globalThis.fetch(input, { ...init, credentials: init?.credentials ?? "include" }),
});

export * from "./api.client";
