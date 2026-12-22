import type { components } from "./generated";
type Schema = components["schemas"];
export type State = Schema["State"];
export type Tunnel = Schema["Tunnel"];
export type Instance = Schema["Instance"];
export type Edit = Schema["Edit"];
export type Node = Schema["Node"];
export type Variant = Schema["Sample"]["variant"];
export class ApiError extends Error {
  constructor(readonly problem: Schema["Problem"]) {
    super(problem.message);
  }
}
async function call(
  path: string,
  method = "GET",
  data?: Edit | Schema["Sample"],
): Promise<State> {
  const response = await fetch("/api/v1/" + path, {
    method,
    headers: data ? { "Content-Type": "application/json" } : undefined,
    body: JSON.stringify(data),
    signal: AbortSignal.timeout(8000),
  });
  if (!response.ok) throw new ApiError(await response.json());
  return response.json();
}
export const getState = () => call("state");
export const syncSample = (variant: Variant) =>
  call("samples/A", "POST", { variant });
export const editTunnel = (instance: string, tunnel: string, edit: Edit) =>
  call(
    `instances/${encodeURIComponent(instance)}/tunnels/${encodeURIComponent(tunnel)}`,
    "PUT",
    edit,
  );
