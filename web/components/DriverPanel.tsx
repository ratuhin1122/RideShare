import { design } from "@/config/design";
import { useState } from "react";
import { formatFare } from "@/components/RiderPanel";

interface Point {
  latitude: number;
  longitude: number;
}

export interface PaidTrip {
  id: string;
  riderId: string;
  vehicleType: string;
  fareMinorUnits: number;
  currencyCode: string;
  pickup: Point;
  destination: Point;
}

interface DriverPanelProps {
  carType?: string;
  onCarTypeChange?: (carType: string) => void;
  tripRequest?: Record<string, unknown> | null;
  paidTrip?: PaidTrip | null;
  onAnswer?: (tripId: string, answer: "ACCEPT" | "DECLINE") => void;
}

function formatPoint(point: Point) {
  return `${point.latitude.toFixed(4)}, ${point.longitude.toFixed(4)}`;
}

export function DriverPanel({
  carType = "SEDAN",
  onCarTypeChange,
  tripRequest,
  paidTrip,
  onAnswer,
}: DriverPanelProps) {
  const [answeredTripId, setAnsweredTripId] = useState<string | null>(null);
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
          {paidTrip ? "Rider ready for pickup" : "Waiting for a rider"}
        </p>
      </div>

      {paidTrip && (
        <div
          className="rounded-2xl border border-emerald-500/30 bg-emerald-500/10 p-4"
          role="status"
        >
          <p className="text-sm font-semibold text-emerald-700 dark:text-emerald-300">
            All set
          </p>
          <p className={`${design.typography.bodySm} mt-1 text-[var(--text-primary)]`}>
            Payment received. The rider is ready to ride. Their pickup is on the map.
          </p>
          <dl className="mt-3 flex flex-col gap-2">
            {[
              ["Trip ID", paidTrip.id],
              ["Rider ID", paidTrip.riderId],
              ["Vehicle", paidTrip.vehicleType],
              ["Fare paid", formatFare(paidTrip.fareMinorUnits, paidTrip.currencyCode)],
              ["Pickup", formatPoint(paidTrip.pickup)],
              ["Destination", formatPoint(paidTrip.destination)],
            ].map(([label, value]) => (
              <div key={label}>
                <dt className={`${design.typography.caption} text-[var(--text-muted)]`}>
                  {label}
                </dt>
                <dd className="break-all text-sm font-medium text-[var(--text-primary)]">
                  {value}
                </dd>
              </div>
            ))}
          </dl>
        </div>
      )}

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

      {trip && String(trip.id ?? "") && answeredTripId !== String(trip.id) && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-6">
          <div
            className={`${design.presets.surfaceCard} w-full max-w-sm p-6`}
            role="dialog"
            aria-modal="true"
            aria-labelledby="trip-request-title"
          >
            <p className={`${design.typography.caption} font-semibold uppercase tracking-wider text-[var(--text-muted)]`}>
              Incoming trip
            </p>
            <h2 id="trip-request-title" className={`mt-2 ${design.typography.h2} text-[var(--text-primary)]`}>
              Accept this ride?
            </h2>
            <p className={`mt-2 break-all ${design.typography.bodySm} text-[var(--text-secondary)]`}>
              Trip {String(trip.id)}
            </p>
            <div className="mt-5 grid grid-cols-2 gap-3">
              <button
                type="button"
                onClick={() => {
                  const tripId = String(trip.id);
                  setAnsweredTripId(tripId);
                  onAnswer?.(tripId, "DECLINE");
                }}
                className="rounded-xl border border-[var(--border-default)] bg-[var(--bg-muted)] px-4 py-3 text-sm font-semibold text-[var(--text-primary)]"
              >
                Decline
              </button>
              <button
                type="button"
                onClick={() => {
                  const tripId = String(trip.id);
                  setAnsweredTripId(tripId);
                  onAnswer?.(tripId, "ACCEPT");
                }}
                className={`${design.presets.primaryAction} justify-center px-4 py-3 text-sm`}
              >
                Accept
              </button>
            </div>
          </div>
        </div>
      )}
    </aside>
  );
}
