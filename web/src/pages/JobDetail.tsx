import { useCallback, useState } from "react";
import { useNavigate, useOutletContext, useParams } from "react-router";
import { api, isActive, type Job, type PortalConfig } from "../api";
import { ResultBadges, StatusBadge } from "../components/StatusBadge";
import StdoutPane from "../components/StdoutPane";
import { fmtTime } from "../format";
import { usePolling } from "../hooks";

export default function JobDetail() {
  const { id } = useParams();
  const cfg = useOutletContext<PortalConfig | null>();
  const nav = useNavigate();
  const [job, setJob] = useState<Job | null>(null);
  const [stdout, setStdout] = useState("");
  const [err, setErr] = useState<string | null>(null);

  const load = useCallback(() => {
    if (!id) return;
    api
      .job(id)
      .then((r) => {
        setJob(r.job);
        setStdout(r.stdout);
        setErr(null);
      })
      .catch((e) => setErr((e as Error).message));
  }, [id]);

  const live = !!job && isActive(job.status);
  usePolling(load, 2000, live);

  const reEnqueue = async () => {
    if (!job) return;
    try {
      const j = await api.enqueue(job.target_index, job.enqueued_by);
      nav(`/benchmark_jobs/${j.id}`);
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  const cancel = async () => {
    if (!job || !confirm(`Job #${job.id} をキャンセルしますか?`)) return;
    try {
      await api.cancel(job.id);
      load();
    } catch (e) {
      setErr((e as Error).message);
    }
  };

  if (err && !job) return <div className="error">{err}</div>;
  if (!job) return <div className="empty">読み込み中...</div>;
  const r = job.result;
  const done = !isActive(job.status);
  return (
    <>
      <div className="page-head">
        <h1>Job #{job.id}</h1>
        <button className="btn btn-light" onClick={load} title="Reload">
          ⟳
        </button>
      </div>
      {err && <div className="error">{err}</div>}
      <div className="row">
        <div className="col-main">
          <section className="card">
            <div className="card-header">Summary</div>
            <div className="card-body kv">
              <div>
                <b>ID:</b> {job.id}
              </div>
              <div>
                <b>Target:</b> #{job.target_index + 1}: {job.target.ip} ({job.target.name})
              </div>
              <div>
                <b>Status:</b> <StatusBadge status={job.status} />
              </div>
              <div>
                <b>Enqueued By:</b> <span className="avatar">👤</span> {job.enqueued_by}
              </div>
              <div>
                <b>Enqueued At:</b> {fmtTime(job.enqueued_at)}
              </div>
              <div>
                <b>Updated At:</b> {fmtTime(job.updated_at)}
              </div>
              <div>
                <b>Started At:</b> {fmtTime(job.started_at)}
              </div>
              <div>
                <b>Finished At:</b> {fmtTime(job.finished_at)}
              </div>
              <div className="cmd">
                <b>Command:</b> <code>{job.command}</code>
              </div>
            </div>
          </section>

          <section className="card">
            <div className="card-header">Result</div>
            <div className="card-body kv">
              <div>
                <ResultBadges status={job.status} passed={r?.passed ?? null} />
              </div>
              <div>
                <b>Marked At:</b> {fmtTime(job.marked_at)}
              </div>
              <div>
                <b>Score:</b> {r?.score ?? 0}
              </div>
              <div>
                <b>Score Breakdown:</b> base={r?.base ?? 0}, deduction={r?.deduction ?? 0}
              </div>
              {r && !r.parsed && done && <div className="warn">この大会の結果の読み取り方が未設定です。pass は exit code、score は 0 で代用しています。</div>}
            </div>
          </section>

          <section className="card">
            <div className="card-header">Conclusion</div>
            <div className="card-body kv">
              <div>
                <b>Reason:</b> {done ? (r?.reason ?? "") : "走行中"}
                {job.exit_code !== null && done && <span className="muted"> (exit {job.exit_code})</span>}
              </div>
              {r && (r.messages ?? []).length > 0 && (
                <div>
                  <b>Messages:</b>
                  <ul className="messages">
                    {r.messages.map((m, i) => (
                      <li key={i}>{m}</li>
                    ))}
                  </ul>
                </div>
              )}
              <StdoutPane text={stdout} live={!done} />
            </div>
          </section>
        </div>
        <aside className="col-side">
          <section className="card">
            <div className="card-header">Re-Enqueue</div>
            <div className="card-body">
              <button className="btn btn-primary" onClick={reEnqueue} disabled={!cfg}>
                Re-Enqueue
              </button>
              <div className="help">同一ベンチ対象サーバーで再度 Enqueue できます。</div>
            </div>
          </section>
          {!done && (
            <section className="card">
              <div className="card-header">Cancel</div>
              <div className="card-body">
                <button className="btn btn-danger" onClick={cancel}>
                  Cancel
                </button>
                <div className="help">走行中のベンチを止めます(SIGTERM、5 秒後に SIGKILL)。</div>
              </div>
            </section>
          )}
        </aside>
      </div>
    </>
  );
}
