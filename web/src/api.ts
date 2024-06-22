import {
  HealthInfo,
  ServiceRouteStats,
  TraceAnalysis,
  TraceFilterState,
  TraceSummary,
  WaterfallSpan,
} from "./types";

const SERVICE_PALETTE = [
  "#38bdf8",
  "#34d399",
  "#a78bfa",
  "#fb923c",
  "#f472b6",
  "#facc15",
  "#2dd4bf",
  "#818cf8",
];

export interface BarGeometry {
  leftPct: number;
  widthPct: number;
  selfWidthPct: number;
}

export function serviceColor(serviceName: string): string {
  let hash = 0;
  for (let i = 0; i < serviceName.length; i++) {
    hash = (hash * 31 + serviceName.charCodeAt(i)) >>> 0;
  }
  return SERVICE_PALETTE[hash % SERVICE_PALETTE.length];
}

export function formatDurationMs(ns: number): string {
  if (!Number.isFinite(ns) || ns <= 0) return "0.00 ms";
  const ms = ns / 1_000_000;
  if (ms < 0.1) return `${(ns / 1_000).toFixed(0)} us`;
  if (ms < 10) return `${ms.toFixed(2)} ms`;
  if (ms < 1000) return `${ms.toFixed(1)} ms`;
  return `${(ms / 1000).toFixed(2)} s`;
}

export function computeBarGeometry(
  span: Pick<WaterfallSpan, "offsetNs" | "durationNs" | "selfTimeNs">,
  traceDurationNs: number
): BarGeometry {
  if (traceDurationNs <= 0) {
    return { leftPct: 0, widthPct: 100, selfWidthPct: 100 };
  }
  const rawLeft = (span.offsetNs / traceDurationNs) * 100;
  const leftPct = Math.max(0, rawLeft);
  const rawWidth = (span.durationNs / traceDurationNs) * 100;
  const widthPct = Math.max(1, rawWidth);
  const selfWidthPct =
    span.durationNs > 0
      ? Math.max(0, Math.min(100, (span.selfTimeNs / span.durationNs) * 100))
      : 100;
  return { leftPct, widthPct, selfWidthPct };
}

export function computeLogOffsetPct(
  logTimeNs: number,
  traceStartNs: number,
  traceDurationNs: number
): number {
  if (traceDurationNs <= 0 || logTimeNs <= traceStartNs) return 0;
  return Math.min(100, ((logTimeNs - traceStartNs) / traceDurationNs) * 100);
}

