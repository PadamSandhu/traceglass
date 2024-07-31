import { formatDurationMs } from "../api";
import { CorrelatedLog, WaterfallSpan } from "../types";

export interface SpanDetailDrawerProps {
  span: WaterfallSpan | null;
  logs: CorrelatedLog[];
  onClose: () => void;
}

export function SpanDetailDrawer({ span, logs, onClose }: SpanDetailDrawerProps) {
  if (!span) {
    return (
      <aside className="detail-drawer detail-drawer-empty">
        <p className="muted-empty">Select a span row to inspect timing, SQL, and attributes.</p>
      </aside>
    );
  }

  const matchingLogs = logs.filter((lg) => lg.spanId && lg.spanId === span.spanId);
  const attrEntries = Object.entries(span.attributes ?? {}).sort(([a], [b]) =>
    a.localeCompare(b)
  );

  return (
    <aside className="detail-drawer" aria-label="Span inspector">
      <div className="drawer-header">
        <div>
          <span className="drawer-svc">{span.serviceName}</span>
          <h3 className="drawer-title">{span.name}</h3>
        </div>
        <button type="button" className="btn btn-secondary btn-xs" onClick={onClose}>
          Close
        </button>
      </div>

      <dl className="meta-grid">
        <div>
          <dt>Span ID</dt>
          <dd className="mono-hash">{span.spanId}</dd>
        </div>
        <div>
          <dt>Parent ID</dt>
          <dd className="mono-hash">{span.parentSpanId || "root"}</dd>
        </div>
        <div>
          <dt>Kind / Status</dt>
          <dd>
            {span.kind} / {span.statusCode}
          </dd>
        </div>
        <div>
          <dt>Total Duration</dt>
          <dd>{formatDurationMs(span.durationNs)}</dd>
        </div>
        <div>
          <dt>Self Time</dt>
          <dd>{formatDurationMs(span.selfTimeNs)}</dd>
        </div>
        <div>
          <dt>Child Time</dt>
          <dd>{formatDurationMs(span.childTimeNs)}</dd>
        </div>
      </dl>

      {span.statusMessage ? (
        <div className="drawer-alert drawer-alert-err">
          <strong>Status Message:</strong> {span.statusMessage}
        </div>
      ) : null}

      {span.clockSkewDetected ? (
        <div className="drawer-alert drawer-alert-warn">
          Clock skew detected ({formatDurationMs(Math.abs(span.skewOffsetNs ?? 0))} before parent start)
        </div>
      ) : null}

      {span.dbStatement ? (
        <div className="drawer-section">
          <h4>SQL Statement</h4>
          {span.normalizedSql ? (
            <div className="sql-box">
              <span className="sql-label">{`Fingerprint #${span.sqlFingerprint}`}</span>
              <code>{span.normalizedSql}</code>
            </div>
          ) : null}
          <div className="sql-box sql-raw">
            <span className="sql-label">Raw db.statement</span>
            <code>{span.dbStatement}</code>
          </div>
        </div>
      ) : null}

      <div className="drawer-section">
        <h4>Attributes ({attrEntries.length})</h4>
        {attrEntries.length === 0 ? (
          <p className="muted-empty">No span attributes recorded.</p>
        ) : (
          <table className="attr-table">
            <tbody>
              {attrEntries.map(([k, v]) => (
                <tr key={k}>
                  <th>{k}</th>
                  <td>{v}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {span.events && span.events.length > 0 ? (
        <div className="drawer-section">
          <h4>Events ({span.events.length})</h4>
          <ul className="event-list">
            {span.events.map((ev, idx) => (
              <li key={`${ev.name}-${idx}`}>
                <span className="mono-hash">
                  +{formatDurationMs(Math.max(0, ev.timeUnixNano - span.startTimeUnixNano))}
                </span>{" "}
                {ev.name}
              </li>
            ))}
          </ul>
        </div>
      ) : null}

      {matchingLogs.length > 0 ? (
        <div className="drawer-section">
          <h4>Span Logs ({matchingLogs.length})</h4>
          <ul className="event-list">
            {matchingLogs.map((lg, idx) => (
              <li key={`${lg.timeUnixNano}-${idx}`}>
                <span className="badge badge-info">{lg.severity}</span> {lg.body}
              </li>
            ))}
          </ul>
        </div>
      ) : null}
    </aside>
  );
}
