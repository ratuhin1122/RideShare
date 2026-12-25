import { design } from "@/config/design";

export interface FareOption {
  vehicleType: "SEDAN" | "SUV" | "VAN" | "UNSPECIFIED";
  fareMinorUnits: number;
  currencyCode: string;
}

export interface TripPreview {
  distanceMeters: number;
  durationSeconds: number;
  estimatedFareMinorUnits: number;
  currencyCode: string;
  route: Array<{ latitude: number; longitude: number }>;
  fareId: string;
  fares: FareOption[];
}

interface RiderPanelProps {
  preview: TripPreview | null;
  loading: boolean;
  error: string | null;
  creating: boolean;
  createdTripID: string | null;
  createError: string | null;
  onSelectVehicle: (fare: FareOption) => void;
  tripAnswer?: Record<string, unknown> | null;
  tripStatus?: Record<string, unknown> | null;
  paymentCheckout?: Record<string, unknown> | null;
  paymentStatus?: "success" | "cancel";
}

export function formatFare(fareMinorUnits: number, currencyCode: string) {
  try {
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: currencyCode || "USD",
    }).format(fareMinorUnits / 100);
  } catch {
    return `$${(fareMinorUnits / 100).toFixed(2)}`;
  }
}

function formatDuration(durationSeconds: number) {
  const totalMinutes = Math.max(1, Math.round(durationSeconds / 60));
  if (totalMinutes < 60) {
    return `${totalMinutes} min`;
  }
  const hours = Math.floor(totalMinutes / 60);
  const minutes = totalMinutes % 60;
  return minutes ? `${hours} hr ${minutes} min` : `${hours} hr`;
}

export function RiderPanel({
  preview,
  loading,
  error,
  creating,
  createdTripID,
  createError,
  onSelectVehicle,
  tripAnswer,
  tripStatus,
  paymentCheckout,
  paymentStatus,
}: RiderPanelProps) {
  const checkoutUrl =
    typeof paymentCheckout?.checkoutUrl === "string"
      ? paymentCheckout.checkoutUrl
      : null;
  const fareMinorUnits =
    typeof paymentCheckout?.fareMinorUnits === "number"
      ? paymentCheckout.fareMinorUnits
      : null;
  const currencyCode =
    typeof paymentCheckout?.currencyCode === "string"
      ? paymentCheckout.currencyCode
      : "USD";

  return (
    <aside
      className={`${design.presets.surfaceCard} flex flex-col gap-5 p-5 sm:p-6`}
      aria-label="Ride options"
    >
      <div>
        <p className={`${design.typography.caption} font-semibold uppercase tracking-wider text-[var(--text-muted)]`}>
          Ride options
        </p>
        <p className="mt-1 text-sm font-semibold text-[var(--text-primary)]">
          Choose a vehicle
        </p>
      </div>

      {loading && (
        <div className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-muted)] p-4">
          <p className="text-sm font-medium text-[var(--text-secondary)]">
            Finding route and fares...
          </p>
        </div>
      )}

      {error && (
        <div className="rounded-2xl border border-red-500/30 bg-red-500/10 p-4 text-sm text-red-700 dark:text-red-300">
          {error}
        </div>
      )}

      {createError && (
        <div className="rounded-2xl border border-red-500/30 bg-red-500/10 p-4 text-sm text-red-700 dark:text-red-300">
          {createError}
        </div>
      )}

      {createdTripID && (
        <div className="rounded-2xl border border-emerald-500/30 bg-emerald-500/10 p-4">
          <p className="text-sm font-semibold text-emerald-700 dark:text-emerald-300">
            Trip created
          </p>
          <p className={`${design.typography.caption} mt-1 break-all text-[var(--text-secondary)]`}>
            {createdTripID}
          </p>
        </div>
      )}

      {tripAnswer && (
        <div className="rounded-2xl border border-[var(--border-default)] bg-[var(--bg-muted)] p-4">
          <p className="text-sm font-semibold text-[var(--text-primary)]">
            {String(tripAnswer.answer ?? "").toUpperCase() === "ACCEPT"
              ? "Driver accepted the trip"
              : String(tripAnswer.answer ?? "").toUpperCase() === "TIMEOUT"
                ? "Driver did not respond. Finding another driver..."
                : "Driver declined. Finding another driver..."}
          </p>
          <p className={`${design.typography.caption} mt-1 text-[var(--text-secondary)]`}>
            Trip {String(tripAnswer.tripId ?? "")}
          </p>
        </div>
      )}

      {tripStatus?.status === "NO_DRIVERS_AVAILABLE" && (
        <div className="rounded-2xl border border-amber-500/30 bg-amber-500/10 p-4">
          <p className="text-sm font-semibold text-amber-700 dark:text-amber-300">
            {String(tripStatus.message ?? "No drivers available")}
          </p>
        </div>
      )}

      {checkoutUrl && (
        <div className="rounded-2xl border border-amber-500/30 bg-amber-500/10 p-4">
          <p className="text-sm font-semibold text-amber-700 dark:text-amber-300">
            Payment required
          </p>
          <p className="mt-1 text-lg font-bold text-[var(--text-primary)]">
            {formatFare(fareMinorUnits ?? 0, currencyCode)}
          </p>
          <button
            type="button"
            onClick={() => {
              window.location.assign(checkoutUrl);
            }}
            className={`${design.presets.primaryAction} mt-3 w-full justify-center py-3 text-sm`}
          >
            Pay
          </button>
        </div>
      )}

      {paymentStatus === "success" && (
        <div className="rounded-2xl border border-emerald-500/30 bg-emerald-500/10 p-4">
          <p className="text-sm font-semibold text-emerald-700 dark:text-emerald-300">
            Payment successful
          </p>
        </div>
      )}
      {paymentStatus === "cancel" && (
        <div className="rounded-2xl border border-amber-500/30 bg-amber-500/10 p-4">
          <p className="text-sm font-semibold text-amber-700 dark:text-amber-300">
            Payment cancelled
          </p>
        </div>
      )}

      {!loading && !error && !preview && (
        <div className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-muted)] p-4">
          <p className="text-sm text-[var(--text-secondary)]">
            Pin a destination to compare rides.
          </p>
        </div>
      )}

      {preview && (
        <>
          <div className="grid grid-cols-2 gap-2">
            <div className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-muted)] p-3">
              <p className={`${design.typography.caption} text-[var(--text-muted)]`}>
                Distance
              </p>
              <p className="mt-1 text-sm font-semibold text-[var(--text-primary)]">
                {(preview.distanceMeters / 1000).toFixed(1)} km
              </p>
            </div>
            <div className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-muted)] p-3">
              <p className={`${design.typography.caption} text-[var(--text-muted)]`}>
                Estimated time
              </p>
              <p className="mt-1 text-sm font-semibold text-[var(--text-primary)]">
                {formatDuration(preview.durationSeconds)}
              </p>
            </div>
          </div>

          <div className="flex flex-col gap-3">
            {preview.fares.map((fare) => (
              <button
                key={fare.vehicleType}
                type="button"
                disabled={creating}
                onClick={() => onSelectVehicle(fare)}
                aria-label={`Select ${fare.vehicleType}`}
                className="flex items-center justify-between rounded-2xl border border-[var(--border-default)] bg-[var(--bg-surface)] p-4 text-left transition-colors hover:border-[var(--text-secondary)]"
              >
                <div>
                  <p className="text-sm font-semibold text-[var(--text-primary)]">
                    {fare.vehicleType === "UNSPECIFIED"
                      ? "Ride"
                      : fare.vehicleType.charAt(0) + fare.vehicleType.slice(1).toLowerCase()}
                  </p>
                  <p className={`${design.typography.caption} mt-1 text-[var(--text-secondary)]`}>
                    {formatDuration(preview.durationSeconds)} trip time
                  </p>
                </div>
                <p className="text-sm font-bold text-[var(--text-primary)]">
                  {formatFare(fare.fareMinorUnits, fare.currencyCode)}
                </p>
              </button>
            ))}
          </div>
        </>
      )}
    </aside>
  );
}
