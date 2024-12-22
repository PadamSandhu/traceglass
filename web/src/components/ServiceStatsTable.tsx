import { useState } from "react";
import { ServiceRouteStats } from "../types";

export interface ServiceStatsTableProps {
  stats: ServiceRouteStats[];
}

type SortKey = "serviceName" | "requestCount" | "errorRate" | "nPlusOneCount" | "p50Ms" | "p95Ms" | "p99Ms";

export function ServiceStatsTable({ stats }: ServiceStatsTableProps) {
  const [sortKey, setSortKey] = useState<SortKey>("p95Ms");
  const [desc, setDesc] = useState(true);

  const toggleSort = (key: SortKey) => {
    if (sortKey === key) {
      setDesc(!desc);
    } else {
      setSortKey(key);
      setDesc(key !== "serviceName");
    }
  };

  const sorted = [...stats].sort((a, b) => {
    const dir = desc ? -1 : 1;
    if (sortKey === "serviceName") {
      return a.serviceName.localeCompare(b.serviceName) * dir;
    }
    return (a[sortKey] - b[sortKey]) * dir;
  });

  if (sorted.length === 0) {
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
            <th>
              <button type="button" onClick={() => toggleSort("serviceName")}>
                Service
              </button>
            </th>
            <th>Route / Operation</th>
            <th className="num">
              <button type="button" onClick={() => toggleSort("requestCount")}>
                Requests
              </button>
            </th>
            <th className="num">
              <button type="button" onClick={() => toggleSort("errorRate")}>
                Error Rate
              </button>
            </th>
            <th className="num">
              <button type="button" onClick={() => toggleSort("nPlusOneCount")}>
                N+1 Hits
              </button>
            </th>
            <th className="num">
              <button type="button" onClick={() => toggleSort("p50Ms")}>
                p50 (ms)
              </button>
            </th>
            <th className="num">
              <button type="button" onClick={() => toggleSort("p95Ms")}>
                p95 (ms)
              </button>
            </th>
            <th className="num">
              <button type="button" onClick={() => toggleSort("p99Ms")}>
                p99 (ms)
              </button>
            </th>
            <th className="num">Max (ms)</th>
          </tr>
        </thead>
        <tbody>
          {sorted.map((row) => (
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
