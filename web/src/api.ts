export type Status = "PENDING" | "RUNNING" | "ERRORED" | "CANCELLED" | "FINISHED";

/** 本物のポータルの ?status= の値。Go 側の statusCodes(api.go)と対応。 */
export const STATUS_CODES: Record<Status, string> = { PENDING: "0", RUNNING: "1", ERRORED: "2", CANCELLED: "3", FINISHED: "4" };
export const STATUSES = Object.keys(STATUS_CODES) as Status[];

export interface Target {
  name: string;
  ip: string;
}

export interface Result {
  passed: boolean;
  score: number;
  base: number;
  deduction: number;
  reason: string;
  messages: string[];
  parsed: boolean;
}

export interface Job {
  id: number;
  target_index: number;
  target: Target;
  command: string;
  status: Status;
  enqueued_by: string;
  enqueued_at: string;
  updated_at: string;
  started_at: string | null;
  finished_at: string | null;
  marked_at: string | null;
  exit_code: number | null;
  result: Result | null;
}

export interface PortalConfig {
  contest: string;
  title: string;
  targets: Target[];
  bench_ip: string;
}

async function call<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, { ...init, headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) } });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(body.error ?? `${res.status} ${res.statusText}`);
  return body as T;
}

export const api = {
  config: () => call<PortalConfig>("/api/config"),
  jobs: (status?: string) =>
    call<{ jobs: Job[] }>(`/api/jobs${status ? `?status=${encodeURIComponent(status)}` : ""}`).then((r) => r.jobs),
  job: (id: number | string) => call<{ job: Job; stdout: string }>(`/api/jobs/${id}`),
  enqueue: (target_index: number, enqueued_by: string) =>
    call<{ job: Job }>("/api/jobs", { method: "POST", body: JSON.stringify({ target_index, enqueued_by }) }).then((r) => r.job),
  cancel: (id: number) => call<{ job: Job }>(`/api/jobs/${id}/cancel`, { method: "POST" }).then((r) => r.job),
};

export const isActive = (s: Status) => s === "PENDING" || s === "RUNNING";
