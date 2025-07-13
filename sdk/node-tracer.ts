import { randomBytes } from "node:crypto";

export type AttributeScalar = string | number | boolean;

export interface SpanOptions {
  traceId?: string;
  parentSpanId?: string;
  kind?: 0 | 1 | 2 | 3 | 4 | 5;
  attributes?: Record<string, AttributeScalar>;
}

export interface RecordedSpan {
  traceId: string;
  spanId: string;
  parentSpanId?: string;
  name: string;
  kind: number;
  startTimeUnixNano: string;
  endTimeUnixNano: string;
  attributes: OtlpKeyValue[];
  status: { code: number; message?: string };
}

export interface RecordedLog {
  traceId: string;
  spanId?: string;
  timeUnixNano: string;
  severityText: string;
  body: { stringValue: string };
  attributes: OtlpKeyValue[];
}

interface OtlpKeyValue {
  key: string;
  value: {
    stringValue?: string;
    intValue?: string;
    doubleValue?: number;
    boolValue?: boolean;
  };
}

function hexId(bytes: number): string {
  return randomBytes(bytes).toString("hex");
}

function nowUnixNano(): bigint {
  const ms = BigInt(Date.now());
  return ms * 1_000_000n;
}

function toOtlpAttributes(attrs?: Record<string, AttributeScalar>): OtlpKeyValue[] {
  if (!attrs) return [];
  return Object.entries(attrs).map(([key, val]) => {
    if (typeof val === "boolean") {
      return { key, value: { boolValue: val } };
    }
    if (typeof val === "number") {
      if (Number.isInteger(val)) {
        return { key, value: { intValue: String(val) } };
      }
      return { key, value: { doubleValue: val } };
    }
    return { key, value: { stringValue: val } };
  });
}

export class ActiveSpan {
  readonly traceId: string;
  readonly spanId: string;
  readonly parentSpanId?: string;
  readonly name: string;
  readonly kind: number;
  private readonly startMono: bigint;
  private readonly startWall: bigint;
  private readonly attrs: Record<string, AttributeScalar>;
  private statusCode = 1;
  private statusMessage?: string;
  private ended = false;
  private readonly onEnd: (span: RecordedSpan) => void;

  constructor(
    name: string,
    opts: SpanOptions,
    onEnd: (span: RecordedSpan) => void
  ) {
    this.traceId = opts.traceId ?? hexId(16);
    this.spanId = hexId(8);
    this.parentSpanId = opts.parentSpanId;
    this.name = name;
    this.kind = opts.kind ?? 1;
    this.startWall = nowUnixNano();
    this.startMono = process.hrtime.bigint();
    this.attrs = { ...(opts.attributes ?? {}) };
    this.onEnd = onEnd;
  }

  setAttribute(key: string, value: AttributeScalar): this {
    this.attrs[key] = value;
    return this;
  }

  setError(err: unknown): this {
    this.statusCode = 2;
    this.statusMessage = err instanceof Error ? err.message : String(err);
    return this;
  }

  end(): RecordedSpan | null {
    if (this.ended) return null;
    this.ended = true;
    const elapsed = process.hrtime.bigint() - this.startMono;
    const endWall = this.startWall + (elapsed > 0n ? elapsed : 1_000n);
    const span: RecordedSpan = {
      traceId: this.traceId,
      spanId: this.spanId,
      parentSpanId: this.parentSpanId,
      name: this.name,
      kind: this.kind,
      startTimeUnixNano: this.startWall.toString(),
      endTimeUnixNano: endWall.toString(),
      attributes: toOtlpAttributes(this.attrs),
      status: {
        code: this.statusCode,
        ...(this.statusMessage ? { message: this.statusMessage } : {}),
      },
    };
    this.onEnd(span);
    return span;
  }
}

export class TraceClient {
  private readonly endpoint: string;
  private readonly serviceName: string;
  private readonly resourceAttrs: Record<string, AttributeScalar>;
  private pendingSpans: RecordedSpan[] = [];
  private pendingLogs: RecordedLog[] = [];

  constructor(
    serviceName: string,
    endpoint = "http://localhost:4318",
    resourceAttrs: Record<string, AttributeScalar> = {}
  ) {
    this.serviceName = serviceName;
    this.endpoint = endpoint.replace(/\/$/, "");
    this.resourceAttrs = resourceAttrs;
  }

  startSpan(name: string, opts: SpanOptions = {}): ActiveSpan {
    return new ActiveSpan(name, opts, (span) => {
      this.pendingSpans.push(span);
    });
  }

  async withSpan<T>(
    name: string,
    opts: SpanOptions,
    fn: (span: ActiveSpan) => Promise<T> | T
  ): Promise<T> {
    const span = this.startSpan(name, opts);
    try {
      const result = await fn(span);
      span.end();
      return result;
    } catch (err) {
      span.setError(err);
      span.end();
      throw err;
    }
  }

  log(
    traceId: string,
    severity: "DEBUG" | "INFO" | "WARN" | "ERROR",
    message: string,
    spanId?: string,
    attributes?: Record<string, AttributeScalar>
  ): void {
    this.pendingLogs.push({
      traceId,
      spanId,
      timeUnixNano: nowUnixNano().toString(),
      severityText: severity,
      body: { stringValue: message },
      attributes: toOtlpAttributes(attributes),
    });
  }

  async flush(): Promise<void> {
    const resource = {
      attributes: toOtlpAttributes({
        "service.name": this.serviceName,
        ...this.resourceAttrs,
      }),
    };

    if (this.pendingSpans.length > 0) {
      const spans = this.pendingSpans;
      this.pendingSpans = [];
      const res = await fetch(`${this.endpoint}/v1/traces`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          resourceSpans: [
            {
              resource,
              scopeSpans: [
                {
                  scope: { name: "traceglass-node-sdk", version: "0.1.0" },
                  spans,
                },
              ],
            },
          ],
        }),
      });
      if (!res.ok) {
        throw new Error(`traceglass /v1/traces returned ${res.status}`);
      }
    }

    if (this.pendingLogs.length > 0) {
      const logRecords = this.pendingLogs;
      this.pendingLogs = [];
      const res = await fetch(`${this.endpoint}/v1/logs`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          resourceLogs: [
            {
              resource,
              scopeLogs: [
                {
                  scope: { name: "traceglass-node-sdk", version: "0.1.0" },
                  logRecords,
                },
              ],
            },
          ],
        }),
      });
      if (!res.ok) {
        throw new Error(`traceglass /v1/logs returned ${res.status}`);
      }
    }
  }
}
