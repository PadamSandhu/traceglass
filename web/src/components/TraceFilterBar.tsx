import clsx from "clsx";
import { TraceFilterState } from "../types";

export interface TraceFilterBarProps {
  filters: TraceFilterState;
  services: string[];
  onChange: (next: TraceFilterState) => void;
  onRefresh: () => void;
  onClear: () => void;
  loading: boolean;
}

export function TraceFilterBar({
  filters,
  services,
  onChange,
  onRefresh,
  onClear,
  loading,
}: TraceFilterBarProps) {
  return (
    <section className="filter-bar" aria-label="Trace filters">
      <div className="filter-group">
        <label htmlFor="service-select" className="filter-label">
          Service
        </label>
        <select
          id="service-select"
          className="filter-input"
          value={filters.service}
          onChange={(e) => onChange({ ...filters, service: e.target.value })}
        >
          <option value="">All services</option>
          {services.map((svc) => (
            <option key={svc} value={svc}>
              {svc}
            </option>
          ))}
        </select>
      </div>

      <div className="filter-group">
        <label htmlFor="min-duration-input" className="filter-label">
          Min ms
        </label>
        <input
          id="min-duration-input"
          type="number"
          min={0}
          step={5}
          placeholder="0"
          className="filter-input filter-input-sm"
          value={filters.minDurationMs}
          onChange={(e) => onChange({ ...filters, minDurationMs: e.target.value })}
        />
      </div>

      <div className="filter-group filter-group-wide">
        <label htmlFor="sql-fingerprint-input" className="filter-label">
          SQL fingerprint
        </label>
        <input
          id="sql-fingerprint-input"
          type="text"
          placeholder="e.g. SELECT * FROM line_items or hash"
          className="filter-input"
          value={filters.sqlFingerprint}
          onChange={(e) => onChange({ ...filters, sqlFingerprint: e.target.value })}
        />
      </div>

      <button
        type="button"
        className={clsx("toggle-pill", filters.hasError && "toggle-pill-error")}
        onClick={() => onChange({ ...filters, hasError: !filters.hasError })}
        aria-pressed={filters.hasError}
      >
        Errors only
      </button>

      <button
        type="button"
        className={clsx("toggle-pill", filters.hasNPlusOne && "toggle-pill-warn")}
        onClick={() => onChange({ ...filters, hasNPlusOne: !filters.hasNPlusOne })}
        aria-pressed={filters.hasNPlusOne}
      >
        N+1 SQL only
      </button>

      <div className="filter-actions">
        <button
          type="button"
          className="btn btn-secondary"
          onClick={onRefresh}
          disabled={loading}
        >
          {loading ? "Loading..." : "Refresh"}
        </button>
        <button type="button" className="btn btn-danger" onClick={onClear}>
          Clear
        </button>
      </div>
    </section>
  );
}
