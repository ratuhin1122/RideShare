import { design } from "@/config/design";

interface DriverPanelProps {
  carType?: string;
  onCarTypeChange?: (carType: string) => void;
  tripRequest?: Record<string, unknown> | null;
}

export function DriverPanel({
  carType = "SEDAN",
  onCarTypeChange,
  tripRequest,
}: DriverPanelProps) {
  const trip =
    typeof tripRequest?.trip === "object" && tripRequest.trip !== null
      ? (tripRequest.trip as Record<string, unknown>)
      : null;

  return (
    <aside
      className={`${design.presets.surfaceCard} flex flex-col gap-6 p-5 sm:p-6`}
      aria-label="Driver profile and availability"
    >
      <div className="flex items-center gap-3">
        <span
          className="flex h-10 w-10 items-center justify-center rounded-xl bg-emerald-600 text-lg font-bold text-white"
          aria-hidden="true"
        >
          R
        </span>
        <div>
          <div className={`${design.typography.h2} text-[var(--text-primary)]`}>
            RideShare
          </div>
          <div className={`${design.typography.caption} font-medium uppercase tracking-wider text-[var(--text-muted)]`}>
            Driver
          </div>
        </div>
      </div>

      <div className="h-px bg-[var(--border-subtle)]" aria-hidden="true" />

      <section aria-labelledby="driver-profile-heading">
        <h2
          id="driver-profile-heading"
          className={`${design.typography.caption} font-semibold uppercase tracking-wider text-[var(--text-muted)]`}
        >
          Profile
        </h2>
        <div className="mt-3 flex items-center gap-3">
          <div
            className="flex h-12 w-12 items-center justify-center rounded-full bg-[var(--bg-muted)] text-lg font-semibold text-[var(--text-primary)]"
            aria-hidden="true"
          >
            D
          </div>
          <div>
            <p className={`${design.typography.bodySm} font-semibold text-[var(--text-primary)]`}>
              Driver
            </p>
            <p className={`${design.typography.caption} text-[var(--text-secondary)]`}>
              RideShare partner
            </p>
          </div>
        </div>
      </section>

      <div>
        <label
          htmlFor="driver-car-type"
          className={`${design.typography.bodySm} font-medium text-[var(--text-primary)]`}
        >
          Car type
        </label>
        <select
          id="driver-car-type"
          value={carType}
          onChange={(event) => onCarTypeChange?.(event.target.value)}
          className="mt-2 w-full rounded-xl border border-[var(--border-default)] bg-[var(--bg-surface)] px-3 py-2.5 text-sm text-[var(--text-primary)] outline-none focus:ring-2 focus:ring-emerald-500/40"
        >
          <option value="SEDAN">Sedan</option>
          <option value="SUV">SUV</option>
          <option value="VAN">Van</option>
        </select>
      </div>

      <div className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-muted)] p-4">
        <p className={`${design.typography.caption} font-medium uppercase tracking-wider text-[var(--text-muted)]`}>
          Status
        </p>
        <p className="mt-2 flex items-center gap-2 text-sm font-semibold text-[var(--text-primary)]">
          <span className="h-2.5 w-2.5 rounded-full bg-emerald-500" aria-hidden="true" />
          Waiting for a rider
        </p>
      </div>

      {trip && (
        <div className="rounded-2xl border border-emerald-500/30 bg-emerald-500/10 p-4">
          <p className="text-sm font-semibold text-emerald-700 dark:text-emerald-300">
            New trip request
          </p>
          <p className={`${design.typography.caption} mt-1 break-all text-[var(--text-secondary)]`}>
            Trip {String(trip.id ?? "")}
          </p>
        </div>
      )}
    </aside>
  );
}
