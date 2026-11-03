import type { Job } from "../api";

/** スコアの推移(FINISHED のジョブだけ)。本物の Timeline に寄せた折れ線。 */
export default function Timeline({ jobs }: { jobs: Job[] }) {
  const pts = jobs
    .filter((j) => j.status === "FINISHED" && j.result)
    .map((j) => ({ t: new Date(j.enqueued_at).getTime(), s: j.result!.score, passed: j.result!.passed, id: j.id }))
    .sort((a, b) => a.t - b.t);
  const W = 900, H = 260, L = 70, R = 50, T = 15, B = 40;
  if (pts.length === 0) return <div className="empty">FINISHED のジョブが増えると折れ線が出ます</div>;
  const t0 = pts[0].t, t1 = Math.max(pts[pts.length - 1].t, t0 + 60_000);
  const smax = Math.max(1, ...pts.map((p) => p.s));
  const step = niceStep(smax / 5);
  const ymax = Math.ceil(smax / step) * step;
  const x = (t: number) => L + ((t - t0) / (t1 - t0)) * (W - L - R);
  const y = (s: number) => T + (1 - s / ymax) * (H - T - B);
  const path = pts.map((p, i) => `${i ? "L" : "M"}${x(p.t).toFixed(1)},${y(p.s).toFixed(1)}`).join(" ");
  const ticks: number[] = [];
  for (let v = 0; v <= ymax; v += step) ticks.push(v);
  const xt = [t0, t0 + (t1 - t0) / 2, t1];
  return (
    <svg viewBox={`0 0 ${W} ${H}`} className="timeline">
      {ticks.map((v) => (
        <g key={v}>
          <line x1={L} x2={W - R} y1={y(v)} y2={y(v)} className="grid" />
          <text x={L - 8} y={y(v) + 4} textAnchor="end" className="tick">
            {v.toLocaleString()}
          </text>
        </g>
      ))}
      {xt.map((t, i) => (
        <text key={i} x={x(t)} y={H - B + 18} textAnchor="middle" className="tick">
          {fmtAxis(t)}
        </text>
      ))}
      <text x={14} y={H / 2} transform={`rotate(-90 14 ${H / 2})`} textAnchor="middle" className="tick">
        Score
      </text>
      <path d={path} className="line" />
      {pts.map((p) => (
        <circle key={p.id} cx={x(p.t)} cy={y(p.s)} r={4} className={p.passed ? "dot" : "dot dot-fail"}>
          <title>
            #{p.id}: {p.s} {p.passed ? "" : "(Failed)"}
          </title>
        </circle>
      ))}
    </svg>
  );
}

function niceStep(raw: number): number {
  const p = Math.pow(10, Math.floor(Math.log10(Math.max(raw, 1))));
  const n = raw / p;
  return (n <= 1 ? 1 : n <= 2 ? 2 : n <= 5 ? 5 : 10) * p;
}

function fmtAxis(t: number): string {
  const d = new Date(t);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getMonth() + 1}/${d.getDate()} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}
