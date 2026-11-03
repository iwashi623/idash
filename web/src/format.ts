const pad = (n: number, w = 2) => String(n).padStart(w, "0");

/** 本物のポータルと同じ `2026-11-03 23:11:41.885` 形式(ブラウザのタイムゾーン)。 */
export function fmtTime(iso: string | null | undefined): string {
  if (!iso) return "N/A";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "N/A";
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}.${pad(d.getMilliseconds(), 3)}`;
}

/** 本物の一覧の Duration と同じ相対表記(a few seconds / a minute / N minutes)。 */
export function humanize(from: string | null | undefined, to: string | null | undefined): string {
  if (!from) return "";
  const a = new Date(from).getTime();
  const b = to ? new Date(to).getTime() : Date.now();
  const s = Math.max(0, Math.round((b - a) / 1000));
  if (s < 45) return "a few seconds";
  if (s < 90) return "a minute";
  const m = Math.round(s / 60);
  if (m < 45) return `${m} minutes`;
  if (m < 90) return "an hour";
  return `${Math.round(m / 60)} hours`;
}
