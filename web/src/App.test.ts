import { createElement } from "react";
import { renderToString } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { TraceClient } from "../../sdk/node-tracer";
import { App } from "./App";
import {
  buildTraceQuery,
  computeBarGeometry,
  computeLogOffsetPct,
  formatDurationMs,
  serviceColor,
} from "./api";
import { NPlusOneBanner } from "./components/NPlusOneBanner";
import { ServiceStatsTable } from "./components/ServiceStatsTable";
import { SpanDetailDrawer } from "./components/SpanDetailDrawer";
import { TraceFilterBar } from "./components/TraceFilterBar";
import { WaterfallView } from "./components/WaterfallView";
import {
  ServiceRouteStats,
  TraceAnalysis,
  TraceFilterState,
  TraceSummary,
  WaterfallSpan,
} from "./types";

const sampleSpanRoot: WaterfallSpan = {
  traceId: "4bf92f3577b34da6a3ce929d0e0e4736",
  spanId: "00f067aa0ba902b7",
  serviceName: "checkout-api",
  name: "POST /v1/orders",
  kind: "SERVER",
  startTimeUnixNano: 1_704_740_000_000_000_000,
  endTimeUnixNano: 1_704_740_000_080_000_000,
  durationNs: 80_000_000,
  statusCode: "ERROR",
  statusMessage: "downstream reserve timeout",
  attributes: { "http.route": "/v1/orders", "http.status_code": "504" },
  events: [{ timeUnixNano: 1_704_740_000_040_000_000, name: "retry.scheduled" }],
  depth: 0,
  offsetNs: 0,
  selfTimeNs: 20_000_000,
  childTimeNs: 60_000_000,
  isCriticalPath: true,
  isOrphan: false,
  clockSkewDetected: false,
};

const sampleSpanSQL: WaterfallSpan = {
  traceId: "4bf92f3577b34da6a3ce929d0e0e4736",
  spanId: "b7ad6b7169203331",
  parentSpanId: "00f067aa0ba902b7",
  serviceName: "inventory-svc",
  name: "SELECT line_items",
  kind: "CLIENT",
  startTimeUnixNano: 1_704_740_000_020_000_000,
  endTimeUnixNano: 1_704_740_000_035_000_000,
  durationNs: 15_000_000,
  statusCode: "OK",
  dbStatement: "SELECT * FROM line_items WHERE order_id = 4812",
  dbSystem: "postgresql",
  attributes: { "db.system": "postgresql" },
  depth: 1,
  offsetNs: 20_000_000,
  selfTimeNs: 15_000_000,
  childTimeNs: 0,
  isCriticalPath: true,
  isOrphan: false,
  clockSkewDetected: false,
  sqlFingerprint: "9a7f12bc01de",
  normalizedSql: "SELECT * FROM line_items WHERE order_id = ?",
  isNPlusOne: true,
};

const sampleAnalysis: TraceAnalysis = {
  traceId: "4bf92f3577b34da6a3ce929d0e0e4736",
  rootService: "checkout-api",
  rootSpanName: "POST /v1/orders",
  startTimeUnixNano: 1_704_740_000_000_000_000,
  endTimeUnixNano: 1_704_740_000_080_000_000,
  durationNs: 80_000_000,
  spanCount: 2,
  errorCount: 1,
  hasError: true,
  hasClockSkew: false,
  orphanCount: 0,
  hasNPlusOne: true,
  nPlusOneWarnings: [
    {
      fingerprintHash: "9a7f12bc01de",
      normalizedSql: "SELECT * FROM line_items WHERE order_id = ?",
      sampleSql: "SELECT * FROM line_items WHERE order_id = 4812",
      parentSpanId: "00f067aa0ba902b7",
      parentSpanName: "POST /v1/orders",
      serviceName: "checkout-api",
      count: 6,
      totalDurationNs: 42_000_000,
      maxGapNs: 2_000_000,
      spanIds: ["b7ad6b7169203331"],
    },
  ],
  spans: [sampleSpanRoot, sampleSpanSQL],
  logs: [
    {
      traceId: "4bf92f3577b34da6a3ce929d0e0e4736",
      spanId: "00f067aa0ba902b7",
      serviceName: "checkout-api",
      timeUnixNano: 1_704_740_000_050_000_000,
      severity: "ERROR",
      body: "inventory reservation failed on warehouse west-2",
    },
  ],
};

const sampleSummaries: TraceSummary[] = [
  {
    traceId: sampleAnalysis.traceId,
    rootService: "checkout-api",
    rootSpanName: "POST /v1/orders",
    services: ["checkout-api", "inventory-svc"],
    startTimeUnixNano: sampleAnalysis.startTimeUnixNano,
    durationNs: sampleAnalysis.durationNs,
    durationMs: 80,
    spanCount: 2,
    logCount: 1,
    errorCount: 1,
    hasError: true,
    hasNPlusOne: true,
    nPlusOneCount: 1,
    hasClockSkew: false,
    orphanCount: 0,
  },
];

const sampleStats: ServiceRouteStats[] = [
  {
    serviceName: "checkout-api",
    route: "/v1/orders",
    requestCount: 12,
    errorCount: 1,
    errorRate: 0.08,
    nPlusOneCount: 2,
    p50Ms: 24.5,
    p95Ms: 78.2,
    p99Ms: 92.4,
    avgMs: 31.1,
    maxMs: 94.0,
  },
];

describe("waterfall geometry and query serialization", () => {
  it("computes bar offsets and self-time ratios accurately", () => {
    const geom = computeBarGeometry(sampleSpanSQL, 80_000_000);
    expect(geom.leftPct).toBe(25);
    expect(geom.widthPct).toBe(18.75);
    expect(geom.selfWidthPct).toBe(100);

    const rootGeom = computeBarGeometry(sampleSpanRoot, 80_000_000);
    expect(rootGeom.leftPct).toBe(0);
    expect(rootGeom.widthPct).toBe(100);
    expect(rootGeom.selfWidthPct).toBe(25);
  });

  it("computes log offsets, durations, and deterministic service colors", () => {
    const pct = computeLogOffsetPct(
      1_704_740_000_040_000_000,
      1_704_740_000_000_000_000,
      80_000_000
    );
    expect(pct).toBe(50);
    expect(formatDurationMs(50_000)).toBe("50 us");
    expect(formatDurationMs(450_000)).toBe("0.45 ms");
    expect(formatDurationMs(12_500_000)).toBe("12.5 ms");
    expect(formatDurationMs(1_500_000_000)).toBe("1.50 s");
    expect(serviceColor("checkout-api")).toBe(serviceColor("checkout-api"));
  });

  it("builds query parameters for active trace filters", () => {
    const filters: TraceFilterState = {
      service: "checkout-api",
      minDurationMs: "25",
      hasError: true,
      hasNPlusOne: true,
      sqlFingerprint: "line_items",
    };
    expect(buildTraceQuery(filters)).toBe(
      "?service=checkout-api&minDurationMs=25&hasError=true&hasNPlusOne=true&sqlFingerprint=line_items"
    );
  });
});

describe("React SSR rendering of TraceGlass components", () => {
  it("renders TraceFilterBar, NPlusOneBanner, WaterfallView, and SpanDetailDrawer", () => {
    const filterHtml = renderToString(
      createElement(TraceFilterBar, {
        filters: {
          service: "checkout-api",
          minDurationMs: "10",
          hasError: true,
          hasNPlusOne: false,
          sqlFingerprint: "",
        },
        services: ["checkout-api", "inventory-svc"],
        onChange: () => {},
        onRefresh: () => {},
        onClear: () => {},
        loading: false,
      })
    );
    expect(filterHtml).toContain("checkout-api");
    expect(filterHtml).toContain("Errors only");

    const bannerHtml = renderToString(
      createElement(NPlusOneBanner, {
        warnings: sampleAnalysis.nPlusOneWarnings,
        onInspectSpan: () => {},
      })
    );
    expect(bannerHtml).toContain("N+1 SQL DETECTED");
    expect(bannerHtml).toContain("SELECT * FROM line_items WHERE order_id = ?");

    const waterfallHtml = renderToString(
      createElement(WaterfallView, {
        trace: sampleAnalysis,
        selectedSpanId: sampleSpanSQL.spanId,
        onSelectSpan: () => {},
      })
    );
    expect(waterfallHtml).toContain("CRIT");
    expect(waterfallHtml).toContain("inventory reservation failed on warehouse west-2");

    const drawerHtml = renderToString(
      createElement(SpanDetailDrawer, {
        span: sampleSpanSQL,
        logs: sampleAnalysis.logs,
        onClose: () => {},
      })
    );
    expect(drawerHtml).toContain("Fingerprint #9a7f12bc01de");
    expect(drawerHtml).toContain("SELECT * FROM line_items WHERE order_id = 4812");
  });

  it("renders ServiceStatsTable and full App workbench views", () => {
    const statsHtml = renderToString(
      createElement(ServiceStatsTable, { stats: sampleStats })
    );
    expect(statsHtml).toContain("/v1/orders");
    expect(statsHtml).toContain("78.20");

    const appTracesHtml = renderToString(
      createElement(App, {
        initialTraces: sampleSummaries,
        initialActiveTrace: sampleAnalysis,
        initialStats: sampleStats,
        initialHealth: {
          status: "ok",
          traceCount: 1,
          spanCount: 2,
          logCount: 1,
          capacity: 500,
        },
        initialView: "traces",
      })
    );
    expect(appTracesHtml).toContain("TraceGlass");
    expect(appTracesHtml).toContain("POST /v1/orders");

    const appServicesHtml = renderToString(
      createElement(App, {
        initialTraces: sampleSummaries,
        initialActiveTrace: sampleAnalysis,
        initialStats: sampleStats,
        initialView: "services",
      })
    );
    expect(appServicesHtml).toContain("Per-Service &amp; Route Latency");
  });

  it("renders clock skew, orphan indicators, and empty drawer states", () => {
    const skewSpan: WaterfallSpan = {
      ...sampleSpanSQL,
      spanId: "skew-orphan-1",
      clockSkewDetected: true,
      skewOffsetNs: -3_000_000,
      isOrphan: true,
    };
    const skewTrace: TraceAnalysis = {
      ...sampleAnalysis,
      hasClockSkew: true,
      orphanCount: 1,
      spans: [sampleSpanRoot, skewSpan],
    };

    const waterfallHtml = renderToString(
      createElement(WaterfallView, {
        trace: skewTrace,
        selectedSpanId: skewSpan.spanId,
        onSelectSpan: () => {},
      })
    );
    expect(waterfallHtml).toContain("SKEW");
    expect(waterfallHtml).toContain("ORPHAN");

    const emptyDrawerHtml = renderToString(
      createElement(SpanDetailDrawer, {
        span: null,
        logs: [],
        onClose: () => {},
      })
    );
    expect(emptyDrawerHtml).toContain("Select a span row to inspect");

    const skewDrawerHtml = renderToString(
      createElement(SpanDetailDrawer, {
        span: skewSpan,
        logs: [],
        onClose: () => {},
      })
    );
    expect(skewDrawerHtml).toContain("Clock skew detected");
  });

  it("builds empty query string when no filters are active and handles zero trace duration", () => {
    expect(
      buildTraceQuery({
        service: "",
        minDurationMs: "",
        hasError: false,
        hasNPlusOne: false,
        sqlFingerprint: "",
      })
    ).toBe("");
    const zeroGeom = computeBarGeometry(sampleSpanRoot, 0);
    expect(zeroGeom).toEqual({ leftPct: 0, widthPct: 100, selfWidthPct: 100 });
  });

  it("emits OTLP trace and log payloads from TraceClient", async () => {
    const requests: Array<{ url: string; body: string }> = [];
    const origFetch = globalThis.fetch;
    globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
      requests.push({
        url: String(input),
        body: String(init?.body ?? ""),
      });
      return new Response(JSON.stringify({ partialSuccess: {} }), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    }) as typeof fetch;

    try {
      const client = new TraceClient("checkout-api", "http://127.0.0.1:4318");
      await client.withSpan(
        "POST /v1/orders",
        { kind: 2, attributes: { "http.route": "/v1/orders" } },
        async (root) => {
          const child = client.startSpan("SELECT line_items", {
            traceId: root.traceId,
            parentSpanId: root.spanId,
            kind: 3,
            attributes: { "db.statement": "SELECT * FROM line_items WHERE order_id = 12" },
          });
          child.end();
          client.log(root.traceId, "INFO", "reserved order items", root.spanId);
        }
      );
      await client.flush();

      expect(requests).toHaveLength(2);
      expect(requests[0].url).toBe("http://127.0.0.1:4318/v1/traces");
      expect(requests[0].body).toContain("checkout-api");
      expect(requests[0].body).toContain("SELECT * FROM line_items WHERE order_id = 12");
      expect(requests[1].url).toBe("http://127.0.0.1:4318/v1/logs");
      expect(requests[1].body).toContain("reserved order items");
    } finally {
      globalThis.fetch = origFetch;
    }
  });
});
