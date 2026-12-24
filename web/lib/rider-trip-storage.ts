import type { TripPreview } from "@/components/RiderPanel";

export interface StoredRiderTrip {
  preview: TripPreview;
  pickup: [number, number];
  destination: [number, number];
  createdTripID: string;
  checkoutUrl?: string;
  fareMinorUnits?: number;
  currencyCode?: string;
  paymentStatus?: "success" | "cancel";
}

const STORAGE_KEY = "rideshare_rider_trip";

export function saveRiderTrip(trip: StoredRiderTrip) {
  if (typeof window === "undefined") {
    return;
  }
  window.sessionStorage.setItem(STORAGE_KEY, JSON.stringify(trip));
}

export function clearRiderTrip() {
  if (typeof window === "undefined") {
    return;
  }
  window.sessionStorage.removeItem(STORAGE_KEY);
}

export function loadRiderTrip(): StoredRiderTrip | null {
  if (typeof window === "undefined") {
    return null;
  }
  const stored = window.sessionStorage.getItem(STORAGE_KEY);
  if (!stored) {
    return null;
  }
  try {
    return JSON.parse(stored) as StoredRiderTrip;
  } catch {
    window.sessionStorage.removeItem(STORAGE_KEY);
    return null;
  }
}

export function setRiderPaymentStatus(status: "success" | "cancel") {
  if (typeof window === "undefined") {
    return;
  }
  const trip = loadRiderTrip();
  if (!trip) {
    window.sessionStorage.setItem(
      STORAGE_KEY,
      JSON.stringify({ paymentStatus: status }),
    );
    return;
  }
  saveRiderTrip({ ...trip, paymentStatus: status });
}
