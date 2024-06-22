export interface HealthInfo {
  status: string;
  traceCount: number;
  spanCount: number;
  logCount: number;
  capacity: number;
}

export interface TraceFilterState {
  service: string;
  minDurationMs: string;
  hasError: boolean;
  hasNPlusOne: boolean;
  sqlFingerprint: string;
}

export interface TraceSummary {
  traceId: string;
  rootService: string;
  rootSpanName: string;
  services: string[];
  startTimeUnixNano: number;
  durationNs: number;
  durationMs: number;
  spanCount: number;
  logCount: number;
  errorCount: number;
  hasError: boolean;
  hasNPlusOne: boolean;
  nPlusOneCount: number;
  hasClockSkew: boolean;
  orphanCount: number;
}

export interface SpanEvent {
  timeUnixNano: number;
  name: string;
  attributes?: Record<string, string>;
}

export interface WaterfallSpan {
  traceId: string;
  spanId: string;
  parentSpanId?: string;
  serviceName: string;
  scopeName?: string;
  name: string;
  kind: string;
  startTimeUnixNano: number;
  endTimeUnixNano: number;
  durationNs: number;
  statusCode: string;
  statusMessage?: string;
  attributes?: Record<string, string>;
  events?: SpanEvent[];
  dbStatement?: string;
  dbSystem?: string;
  httpRoute?: string;
  httpMethod?: string;
  httpStatusCode?: number;
  depth: number;
  offsetNs: number;
  selfTimeNs: number;
  childTimeNs: number;
  isCriticalPath: boolean;
  isOrphan: boolean;
  clockSkewDetected: boolean;
  skewOffsetNs?: number;
  sqlFingerprint?: string;
  normalizedSql?: string;
  isNPlusOne?: boolean;
}

export interface NPlusOneWarning {
  fingerprintHash: string;
  normalizedSql: string;
  sampleSql: string;
  parentSpanId: string;
  parentSpanName: string;
  serviceName: string;
  count: number;
  totalDurationNs: number;
  maxGapNs: number;
  spanIds: string[];
}

export interface CorrelatedLog {
  traceId: string;
  spanId?: string;
  serviceName: string;
  timeUnixNano: number;
  severity: string;
  body: string;
  attributes?: Record<string, string>;
}

export interface TraceAnalysis {
  traceId: string;
  rootService: string;
  rootSpanName: string;
  startTimeUnixNano: number;
  endTimeUnixNano: number;
  durationNs: number;
  spanCount: number;
  errorCount: number;
  hasError: boolean;
  hasClockSkew: boolean;
  orphanCount: number;
  hasNPlusOne: boolean;
  nPlusOneWarnings: NPlusOneWarning[];
  spans: WaterfallSpan[];
  logs: CorrelatedLog[];
}

export interface ServiceRouteStats {
  serviceName: string;
  route: string;
  requestCount: number;
  errorCount: number;
  errorRate: number;
  nPlusOneCount: number;
  p50Ms: number;
  p95Ms: number;
  p99Ms: number;
  avgMs: number;
  maxMs: number;
}
