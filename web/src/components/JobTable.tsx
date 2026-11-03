import { Link } from "react-router";
import type { Job } from "../api";
import { fmtTime, humanize } from "../format";
import { StatusBadge } from "./StatusBadge";

export default function JobTable({ jobs }: { jobs: Job[] }) {
  return (
    <table className="table">
      <thead>
        <tr>
          <th>ID</th>
          <th className="num">Score</th>
          <th>Status</th>
          <th>Time</th>
          <th>Duration</th>
          <th>Enqueued by</th>
        </tr>
      </thead>
      <tbody>
        {jobs.map((j) => (
          <tr key={j.id}>
            <td>
              <Link to={`/benchmark_jobs/${j.id}`}>#{j.id}</Link>
            </td>
            <td className="num">{j.result && j.status === "FINISHED" ? j.result.score : ""}</td>
            <td>
              <StatusBadge status={j.status} />
            </td>
            <td>{fmtTime(j.enqueued_at)}</td>
            <td>{j.started_at ? humanize(j.started_at, j.finished_at) : ""}</td>
            <td>{j.enqueued_by}</td>
          </tr>
        ))}
        {jobs.length === 0 && (
          <tr>
            <td colSpan={6} className="empty">
              ジョブはまだありません
            </td>
          </tr>
        )}
      </tbody>
    </table>
  );
}
