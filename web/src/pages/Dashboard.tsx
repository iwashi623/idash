import { useCallback, useState } from "react";
import { Link, useOutletContext } from "react-router";
import { api, type Job, type PortalConfig } from "../api";
import EnqueueForm from "../components/EnqueueForm";
import JobTable from "../components/JobTable";
import Timeline from "../components/Timeline";
import { usePolling } from "../hooks";

export default function Dashboard() {
  const cfg = useOutletContext<PortalConfig | null>();
  const [jobs, setJobs] = useState<Job[]>([]);
  const load = useCallback(() => {
    api.jobs().then(setJobs).catch(() => {});
  }, []);
  usePolling(load, 5000);
  const best = Math.max(0, ...jobs.filter((j) => j.status === "FINISHED" && j.result?.passed).map((j) => j.result!.score));
  const latest = jobs.find((j) => j.status === "FINISHED");
  return (
    <>
      <div className="row">
        <section className="col-main">
          <h3>Timeline</h3>
          <div className="card card-body">
            <Timeline jobs={jobs} />
            <div className="legend">
              Best: <b>{best.toLocaleString()}</b> / Latest: <b>{latest?.result?.score.toLocaleString() ?? "-"}</b>
              {latest && !latest.result?.passed && <span className="badge badge-danger">Failed</span>}
            </div>
          </div>
        </section>
      </div>
      <div className="row">
        <section className="col-main">
          <h3>Job List</h3>
          <div className="card">
            <JobTable jobs={jobs.slice(0, 5)} />
            <div className="card-footer">
              <Link to="/benchmark_jobs">Show All</Link>
            </div>
          </div>
        </section>
        <section className="col-side">
          <h3>Job Enqueue Form</h3>
          <div className="card card-body">
            <EnqueueForm cfg={cfg} />
          </div>
        </section>
      </div>
    </>
  );
}
