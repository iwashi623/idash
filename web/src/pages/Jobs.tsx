import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useOutletContext, useSearchParams } from "react-router";
import { api, STATUS_CODES, STATUSES, type Job, type PortalConfig } from "../api";
import EnqueueForm from "../components/EnqueueForm";
import JobTable from "../components/JobTable";
import { usePolling } from "../hooks";

export default function Jobs() {
  const cfg = useOutletContext<PortalConfig | null>();
  const [params, setParams] = useSearchParams();
  const status = params.get("status") ?? "";
  const [sel, setSel] = useState(status);
  useEffect(() => setSel(status), [status]); // 戻る / 進むで URL が変わったらセレクトも合わせる
  const [jobs, setJobs] = useState<Job[]>([]);
  const load = useCallback(() => {
    api.jobs(status).then(setJobs).catch(() => {});
  }, [status]);
  usePolling(load, 5000);
  const filter = (e: FormEvent) => {
    e.preventDefault();
    setParams(sel ? { status: sel } : {});
  };
  return (
    <>
      <h1>Benchmark Jobs</h1>
      <div className="card card-body">
        <EnqueueForm cfg={cfg} />
      </div>
      <form onSubmit={filter} className="card card-body filter">
        <label className="field">
          Status
          <select value={sel} onChange={(e) => setSel(e.target.value)}>
            <option value="">-----</option>
            {STATUSES.map((s) => (
              <option key={s} value={STATUS_CODES[s]}>
                {s}
              </option>
            ))}
          </select>
        </label>
        <button type="submit" className="btn btn-secondary">
          Filter
        </button>
      </form>
      <div className="card">
        <JobTable jobs={jobs} />
      </div>
    </>
  );
}
