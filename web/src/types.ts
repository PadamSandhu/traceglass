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

