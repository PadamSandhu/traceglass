import clsx from "clsx";
import {
  computeBarGeometry,
  computeLogOffsetPct,
  formatDurationMs,
  serviceColor,
} from "../api";
import { CorrelatedLog, TraceAnalysis, WaterfallSpan } from "../types";

export interface WaterfallViewProps {
  trace: TraceAnalysis;
  selectedSpanId: string | null;
  onSelectSpan: (span: WaterfallSpan) => void;
}

export function WaterfallView({
  trace,
  selectedSpanId,
  onSelectSpan,
}: WaterfallViewProps) {
  const ticks = [0, 0.25, 0.5, 0.75, 1];

  return (
    <div className="waterfall-container">
      <div className="waterfall-axis">
        <div className="waterfall-label-col">Span / Service</div>
        <div className="waterfall-timeline-col">
          <div className="axis-ticks">
            {ticks.map((t) => (
              <span key={t} className="axis-tick" style={{ left: `${t * 100}%` }}>
                {formatDurationMs(trace.durationNs * t)}
              </span>
            ))}
          </div>
        </div>
      </div>

      <div className="waterfall-rows" role="list">
        {trace.spans.map((sp) => {
          const bar = computeBarGeometry(sp, trace.durationNs);
          const color = serviceColor(sp.serviceName);
          const isSelected = sp.spanId === selectedSpanId;

          return (
            <button
              key={sp.spanId}
              type="button"
              role="listitem"
              className={clsx(
                "waterfall-row",
                isSelected && "waterfall-row-selected",
                sp.statusCode === "ERROR" && "waterfall-row-error",
                sp.isCriticalPath && "waterfall-row-critical"
              )}
              onClick={() => onSelectSpan(sp)}
            >
              <div
                className="waterfall-label-col"
                style={{ paddingLeft: `${10 + Math.min(sp.depth, 8) * 14}px` }}
              >
                <span
                  className="svc-dot"
                  style={{ backgroundColor: color }}
                  aria-hidden="true"
                />
                <span className="span-svc-tag">{sp.serviceName}</span>
                <span className="span-name-text" title={sp.name}>
                  {sp.name}
                </span>
                <span className="span-badges">
                  {sp.isCriticalPath ? <span className="badge badge-crit">CRIT</span> : null}
                  {sp.isNPlusOne ? <span className="badge badge-warn">N+1</span> : null}
                  {sp.statusCode === "ERROR" ? (
                    <span className="badge badge-err">ERR</span>
                  ) : null}
                  {sp.clockSkewDetected ? (
                    <span className="badge badge-skew">SKEW</span>
                  ) : null}
                  {sp.isOrphan ? <span className="badge badge-orphan">ORPHAN</span> : null}
                </span>
              </div>

              <div className="waterfall-timeline-col">
                <div className="timeline-track">
                  <div
                    className={clsx(
                      "timeline-bar",
                      sp.isCriticalPath && "timeline-bar-critical",
                      sp.statusCode === "ERROR" && "timeline-bar-error"
                    )}
                    style={{
                      left: `${bar.leftPct}%`,
                      width: `${bar.widthPct}%`,
                      backgroundColor: color,
                    }}
                  >
                    <div
                      className="timeline-self-fill"
                      style={{ width: `${bar.selfWidthPct}%` }}
                    />
                  </div>
                  <span
                    className="timeline-duration-label"
                    style={{
                      left: `${Math.min(88, bar.leftPct + bar.widthPct + 0.8)}%`,
                    }}
                  >
                    {formatDurationMs(sp.durationNs)}
                  </span>
                </div>
              </div>
            </button>
          );
        })}
      </div>

      <CorrelatedLogTimeline
        logs={trace.logs}
        traceStartNs={trace.startTimeUnixNano}
        traceDurationNs={trace.durationNs}
      />
    </div>
  );
}

interface CorrelatedLogTimelineProps {
  logs: CorrelatedLog[];
  traceStartNs: number;
  traceDurationNs: number;
}

function CorrelatedLogTimeline({
  logs,
  traceStartNs,
  traceDurationNs,
}: CorrelatedLogTimelineProps) {
  return (
    <section className="logs-panel" aria-label="Correlated trace logs">
      <div className="logs-header">
        <h3>Correlated Logs ({logs.length})</h3>
        {traceDurationNs > 0 && logs.length > 0 ? (
          <div className="log-marker-strip">
            {logs.map((lg, idx) => {
              const leftPct = computeLogOffsetPct(
                lg.timeUnixNano,
                traceStartNs,
                traceDurationNs
              );
              return (
                <span
                  key={`${lg.timeUnixNano}-${idx}`}
                  className={clsx(
                    "log-marker-dot",
                    lg.severity === "ERROR" || lg.severity === "FATAL"
                      ? "log-marker-err"
                      : "log-marker-info"
                  )}
                  style={{ left: `${leftPct}%` }}
                  title={`${lg.severity}: ${lg.body}`}
                />
              );
            })}
          </div>
        ) : null}
      </div>

      {logs.length === 0 ? (
        <p className="muted-empty">No trace-correlated logs recorded for this trace.</p>
      ) : (
        <div className="logs-list">
          {logs.map((lg, idx) => {
            const offsetNs =
              lg.timeUnixNano >= traceStartNs ? lg.timeUnixNano - traceStartNs : 0;
            return (
              <div key={`${lg.timeUnixNano}-${idx}`} className="log-row">
                <span className="log-offset">+{formatDurationMs(offsetNs)}</span>
                <span
                  className={clsx(
                    "badge",
                    lg.severity === "ERROR" || lg.severity === "FATAL"
                      ? "badge-err"
                      : lg.severity === "WARN"
                      ? "badge-warn"
                      : "badge-info"
                  )}
                >
                  {lg.severity}
                </span>
                <span className="log-svc">{lg.serviceName}</span>
                {lg.spanId ? <span className="mono-hash">{lg.spanId.slice(0, 8)}</span> : null}
                <span className="log-body">{lg.body}</span>
              </div>
            );
          })}
        </div>
      )}
    </section>
  );
}
