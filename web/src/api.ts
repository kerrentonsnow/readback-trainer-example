// The shapes below match contracts/openapi.yaml.
export interface Scenario { id: string; title: string; callsign: string; clearance: string }
export interface Result { label: string; ok: boolean; critical: boolean }
export interface Attempt {
  id: number; scenario_id: string; transcript: string; created_at: string;
  passed: boolean; score: number; results: Result[]; feedback: string; source: "ai" | "rules";
}

async function call<T>(url: string, init?: RequestInit): Promise<T> {
  const response = await fetch(url, init);
  const body = await response.json().catch(() => ({ error: "The server is not responding" }));
  if (!response.ok) throw new Error(body.error);
  return body as T;
}

export const getScenarios = () => call<Scenario[]>("/api/scenarios");
export const getAttempts = () => call<Attempt[] | null>("/api/attempts").then((a) => a ?? []);
export const audioUrl = (id: string) => `/api/scenarios/${id}/audio`;

export function submit(id: string, readback: Blob | string): Promise<Attempt> {
  const typed = typeof readback === "string";
  return call<Attempt>(`/api/scenarios/${id}/attempts`, {
    method: "POST",
    headers: { "Content-Type": typed ? "application/json" : "audio/wav" },
    body: typed ? JSON.stringify({ text: readback }) : readback,
  });
}
