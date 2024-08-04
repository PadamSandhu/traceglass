import { ServiceRouteStats } from "../types";

export interface ServiceStatsTableProps {
  stats: ServiceRouteStats[];
}

export function ServiceStatsTable({ stats }: ServiceStatsTableProps) {
  if (stats.length === 0) {
    return (
      <div className="empty-state">
        <p>No service latency metrics collected yet. Send OTLP spans to /v1/traces.</p>
      </div>
    );
  }

  return (
    <section className="stats-table-wrap" aria-label="Service latency statistics">
      <table className="stats-table">
        <thead>
          <tr>
            <th>Service</th>
            <th>Route / Operation</th>
            <th className="num">Requests</th>
            <th className="num">Error Rate</th>
            <th className="num">N+1 Hits</th>
            <th className="num">p50 (ms)</th>
            <th className="num">p95 (ms)</th>
            <th className="num">p99 (ms)</th>
            <th className="num">Max (ms)</th>
          </tr>
        </thead>
        <tbody>
          {stats.map((row) => (
            <tr key={`${row.serviceName}:${row.route}`}>
              <td className="svc-cell">{row.serviceName}</td>
              <td className="mono-route">{row.route}</td>
              <td className="num">{row.requestCount}</td>
              <td className="num">
                <span className={row.errorRate > 0 ? "text-err" : ""}>
                  {(row.errorRate * 100).toFixed(1)}%
                </span>
              </td>
              <td className="num">
                {row.nPlusOneCount > 0 ? (
                  <span className="badge badge-warn">{row.nPlusOneCount}</span>
                ) : (
                  "0"
                )}
              </td>
              <td className="num">{row.p50Ms.toFixed(2)}</td>
              <td className="num">{row.p95Ms.toFixed(2)}</td>
              <td className="num">{row.p99Ms.toFixed(2)}</td>
              <td className="num">{row.maxMs.toFixed(2)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}
