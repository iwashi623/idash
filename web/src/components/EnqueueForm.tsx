import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router";
import { api, type PortalConfig } from "../api";

const NAME_KEY = "portal.enqueued_by";

export default function EnqueueForm({ cfg, defaultTarget = 0 }: { cfg: PortalConfig | null; defaultTarget?: number }) {
  const nav = useNavigate();
  const [name, setName] = useState(() => localStorage.getItem(NAME_KEY) ?? "");
  const [target, setTarget] = useState(defaultTarget);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (!cfg) return;
    setBusy(true);
    setErr(null);
    try {
      localStorage.setItem(NAME_KEY, name);
      const job = await api.enqueue(target, name);
      nav(`/benchmark_jobs/${job.id}`);
    } catch (e) {
      setErr((e as Error).message);
      setBusy(false);
    }
  };

  return (
    <form onSubmit={submit} className="enqueue-form">
      <div className="enqueue-row">
        <button type="submit" className="btn btn-primary" disabled={busy || !cfg}>
          Enqueue
        </button>
        {cfg && cfg.targets.length > 1 && (
          <label className="field">
            Target
            <select value={target} onChange={(e) => setTarget(Number(e.target.value))}>
              {cfg.targets.map((t, i) => (
                <option key={i} value={i}>
                  #{i + 1}: {t.ip} ({t.name})
                </option>
              ))}
            </select>
          </label>
        )}
        <label className="field">
          Enqueued by
          <input value={name} onChange={(e) => setName(e.target.value)} placeholder="名前" />
        </label>
      </div>
      <div className="help">Enqueue を押すと計測を開始します。</div>
      {err && <div className="error">{err}</div>}
    </form>
  );
}
