import { formatDurationMs } from "../api";
import { NPlusOneWarning } from "../types";

export interface NPlusOneBannerProps {
  warnings: NPlusOneWarning[];
  onInspectSpan: (spanId: string) => void;
}

export function NPlusOneBanner({ warnings, onInspectSpan }: NPlusOneBannerProps) {
  if (!warnings || warnings.length === 0) {
    return null;
  }

  return (
    <section className="nplus1-banner" aria-label="N+1 SQL query warnings">
      <div className="nplus1-header">
        <span className="badge badge-warn">N+1 SQL DETECTED</span>
        <span className="nplus1-subtitle">
          {warnings.length} repeated query {warnings.length === 1 ? "burst" : "bursts"} found
        </span>
      </div>
      <div className="nplus1-list">
        {warnings.map((w) => (
          <div key={`${w.parentSpanId}-${w.fingerprintHash}`} className="nplus1-item">
            <div className="nplus1-meta">
              <span className="nplus1-count">{w.count}x</span>
              <span className="nplus1-parent">
                {w.serviceName} / {w.parentSpanName}
              </span>
              <span className="nplus1-duration">
                {formatDurationMs(w.totalDurationNs)} total DB time
              </span>
              <span className="mono-hash">#{w.fingerprintHash}</span>
              {w.parentSpanId ? (
                <button
                  type="button"
                  className="btn-link"
                  onClick={() => onInspectSpan(w.parentSpanId)}
                >
                  Inspect parent
                </button>
              ) : null}
            </div>
            <code className="nplus1-sql">{w.normalizedSql}</code>
          </div>
        ))}
      </div>
    </section>
  );
}
