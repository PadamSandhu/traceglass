import { useCallback, useEffect, useMemo, useState } from "react";
import clsx from "clsx";
import {
  clearAllTraces,
  fetchHealth,
  fetchServiceStats,
  fetchTraceDetail,
  fetchTraces,
  formatDurationMs,
} from "./api";
import { NPlusOneBanner } from "./components/NPlusOneBanner";
import { ServiceStatsTable } from "./components/ServiceStatsTable";
import { SpanDetailDrawer } from "./components/SpanDetailDrawer";
import { TraceFilterBar } from "./components/TraceFilterBar";
import { WaterfallView } from "./components/WaterfallView";
import {
  HealthInfo,
  ServiceRouteStats,
  TraceAnalysis,
  TraceFilterState,
  TraceSummary,
  WaterfallSpan,
} from "./types";

export interface AppProps {
  initialTraces?: TraceSummary[];
  initialActiveTrace?: TraceAnalysis | null;
  initialStats?: ServiceRouteStats[];
  initialHealth?: HealthInfo | null;
  initialView?: "traces" | "services";
}

const DEFAULT_FILTERS: TraceFilterState = {
  service: "",
  minDurationMs: "",
  hasError: false,
  hasNPlusOne: false,
  sqlFingerprint: "",
};

export function App({
  initialTraces,
  initialActiveTrace = null,
  initialStats,
  initialHealth = null,
  initialView = "traces",
}: AppProps) {
  const [view, setView] = useState<"traces" | "services">(initialView);
  const [filters, setFilters] = useState<TraceFilterState>(DEFAULT_FILTERS);
  const [traces, setTraces] = useState<TraceSummary[]>(initialTraces ?? []);
  const [activeTrace, setActiveTrace] = useState<TraceAnalysis | null>(
    initialActiveTrace
  );
  const [selectedSpan, setSelectedSpan] = useState<WaterfallSpan | null>(
    initialActiveTrace?.spans[0] ?? null
  );
  const [stats, setStats] = useState<ServiceRouteStats[]>(initialStats ?? []);
  const [health, setHealth] = useState<HealthInfo | null>(initialHealth);
  const [loading, setLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const loadOverview = useCallback(async () => {
    setLoading(true);
    setErrorMsg(null);
    try {
      const [h, list, svcStats] = await Promise.all([
        fetchHealth(),
        fetchTraces(filters),
        fetchServiceStats(),
      ]);
      setHealth(h);
      setTraces(list);
      setStats(svcStats);
      if (list.length > 0) {
        const nextId =
          activeTrace && list.some((t) => t.traceId === activeTrace.traceId)
            ? activeTrace.traceId
            : list[0].traceId;
        const detail = await fetchTraceDetail(nextId);
        setActiveTrace(detail);
        setSelectedSpan((prev) =>
          prev && detail.spans.some((s) => s.spanId === prev.spanId)
            ? prev
            : detail.spans[0] ?? null
        );
      } else {
        setActiveTrace(null);
        setSelectedSpan(null);
      }
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Failed to load traces");
    } finally {
      setLoading(false);
    }
  }, [filters, activeTrace]);

  useEffect(() => {
    if (initialTraces !== undefined) return;
    void loadOverview();
  }, [filters]);

  const handleSelectTrace = async (traceId: string) => {
    setLoading(true);
    setErrorMsg(null);
    try {
      const detail = await fetchTraceDetail(traceId);
      setActiveTrace(detail);
      setSelectedSpan(detail.spans[0] ?? null);
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Failed to load trace");
    } finally {
      setLoading(false);
    }
  };

  const handleClear = async () => {
    try {
      await clearAllTraces();
      setTraces([]);
      setActiveTrace(null);
      setSelectedSpan(null);
      setStats([]);
      const h = await fetchHealth();
      setHealth(h);
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Failed to clear traces");
    }
  };

  const knownServices = useMemo(() => {
    const set = new Set<string>();
    for (const tr of traces) {
      for (const s of tr.services) {
        set.add(s);
      }
    }
    for (const row of stats) {
      set.add(row.serviceName);
    }
    return Array.from(set).sort();
  }, [traces, stats]);

  const inspectSpanById = (spanId: string) => {
    if (!activeTrace) return;
    const found = activeTrace.spans.find((s) => s.spanId === spanId);
    if (found) setSelectedSpan(found);
  };

  return (
    <div className="app-shell">
      <header className="topbar">
        <div className="brand">
          <svg
            className="brand-mark"
            width="22"
            height="22"
            viewBox="0 0 24 24"
            fill="none"
            aria-hidden="true"
          >
            <rect x="2" y="4" width="14" height="4" rx="1.5" fill="#38bdf8" />
            <rect x="6" y="10" width="16" height="4" rx="1.5" fill="#34d399" />
            <rect x="4" y="16" width="11" height="4" rx="1.5" fill="#fb923c" />
          </svg>
          <span className="brand-name">TraceGlass</span>
          <span className="brand-sub">OTLP Waterfall &amp; SQL Profiler</span>
        </div>

        <nav className="nav-tabs" aria-label="Primary views">
          <button
            type="button"
            className={clsx("nav-tab", view === "traces" && "nav-tab-active")}
            onClick={() => setView("traces")}
          >
            Traces ({traces.length})
          </button>
          <button
            type="button"
            className={clsx("nav-tab", view === "services" && "nav-tab-active")}
            onClick={() => setView("services")}
          >
            Service Latency ({stats.length})
          </button>
        </nav>

        <div className="health-strip">
          {health ? (
            <>
              <span className="health-dot" aria-hidden="true" />
              <span>{health.traceCount} traces</span>
              <span>{health.spanCount} spans</span>
              <span>{health.logCount} logs</span>
            </>
          ) : (
            <span>Collector ready</span>
          )}
        </div>
      </header>

      {errorMsg ? (
        <div className="error-banner" role="alert">
          {errorMsg}
        </div>
      ) : null}

      {view === "services" ? (
        <main className="services-main">
          <div className="section-heading">
            <h2>Per-Service &amp; Route Latency</h2>
            <button
              type="button"
              className="btn btn-secondary"
              onClick={() => void loadOverview()}
            >
              Refresh
            </button>
          </div>
          <ServiceStatsTable stats={stats} />
        </main>
      ) : (
        <main className="traces-main">
          <TraceFilterBar
            filters={filters}
            services={knownServices}
            onChange={setFilters}
            onRefresh={() => void loadOverview()}
            onClear={() => void handleClear()}
            loading={loading}
          />

          <div className="workspace-grid">
            <aside className="trace-list" aria-label="Trace list">
              {traces.length === 0 ? (
                <div className="empty-state">
                  <p>No traces match the active filters.</p>
                </div>
              ) : (
                traces.map((tr) => {
                  const selected = activeTrace?.traceId === tr.traceId;
                  return (
                    <button
                      key={tr.traceId}
                      type="button"
                      className={clsx("trace-card", selected && "trace-card-selected")}
                      onClick={() => void handleSelectTrace(tr.traceId)}
                    >
                      <div className="trace-card-top">
                        <span className="trace-card-svc">{tr.rootService}</span>
                        <span className="trace-card-dur">
                          {formatDurationMs(tr.durationNs)}
                        </span>
                      </div>
                      <div className="trace-card-op">{tr.rootSpanName}</div>
                      <div className="trace-card-bottom">
                        <span className="mono-hash">{tr.traceId.slice(0, 12)}</span>
                        <span className="trace-card-counts">
                          {tr.spanCount} spans
                          {tr.logCount > 0 ? ` / ${tr.logCount} logs` : ""}
                        </span>
                      </div>
                      {(tr.hasError || tr.hasNPlusOne || tr.hasClockSkew) ? (
                        <div className="trace-card-flags">
                          {tr.hasError ? <span className="badge badge-err">ERR</span> : null}
                          {tr.hasNPlusOne ? (
                            <span className="badge badge-warn">
                              N+1 ({tr.nPlusOneCount})
                            </span>
                          ) : null}
                          {tr.hasClockSkew ? (
                            <span className="badge badge-skew">SKEW</span>
                          ) : null}
                        </div>
                      ) : null}
                    </button>
                  );
                })
              )}
            </aside>

            <section className="trace-detail-pane">
              {!activeTrace ? (
                <div className="empty-state">
                  <p>Select a trace to inspect its span waterfall and SQL diagnostics.</p>
                </div>
              ) : (
                <>
                  <div className="trace-summary-header">
                    <div>
                      <h2 className="trace-title">
                        {activeTrace.rootService} — {activeTrace.rootSpanName}
                      </h2>
                      <div className="trace-meta-row">
                        <span className="mono-hash">traceId: {activeTrace.traceId}</span>
                        <span>Duration: {formatDurationMs(activeTrace.durationNs)}</span>
                        <span>Spans: {activeTrace.spanCount}</span>
                        {activeTrace.hasClockSkew ? (
                          <span className="badge badge-skew">CLOCK SKEW</span>
                        ) : null}
                        {activeTrace.orphanCount > 0 ? (
                          <span className="badge badge-orphan">
                            {activeTrace.orphanCount} ORPHAN
                          </span>
                        ) : null}
                      </div>
                    </div>
                  </div>

                  <NPlusOneBanner
                    warnings={activeTrace.nPlusOneWarnings}
                    onInspectSpan={inspectSpanById}
                  />

                  <WaterfallView
                    trace={activeTrace}
                    selectedSpanId={selectedSpan?.spanId ?? null}
                    onSelectSpan={setSelectedSpan}
                  />
                </>
              )}
            </section>

            <SpanDetailDrawer
              span={selectedSpan}
              logs={activeTrace?.logs ?? []}
              onClose={() => setSelectedSpan(null)}
            />
          </div>
        </main>
      )}
    </div>
  );
}

export default App;
