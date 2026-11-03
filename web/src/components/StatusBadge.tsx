import type { Status } from "../api";

export function StatusBadge({ status }: { status: Status }) {
  return <span className={`badge status-${status.toLowerCase()}`}>{status}</span>;
}

export function ResultBadges({ status, passed }: { status: Status; passed: boolean | null }) {
  if (status === "PENDING" || status === "RUNNING") return <span className="badge badge-warn">In progress</span>;
  if (status === "CANCELLED") return <span className="badge badge-dark">Cancelled</span>;
  if (status === "ERRORED") return <span className="badge badge-danger">Errored</span>;
  return (
    <>
      <span className="badge badge-info">Finished</span>{" "}
      {passed ? <span className="badge badge-ok">Passed</span> : <span className="badge badge-danger">Failed</span>}
    </>
  );
}
