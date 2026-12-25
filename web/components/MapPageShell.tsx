"use client";

import { useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { DriverPanel, type PaidTrip } from "@/components/DriverPanel";
import { RideMap } from "@/components/RideMap";
import {
  RiderPanel,
  type FareOption,
  type TripPreview,
} from "@/components/RiderPanel";
import { design } from "@/config/design";
import { useTabUserId } from "@/lib/user-id";
import { useGatewayWebSocket } from "@/lib/use-gateway-websocket";
import {
  clearRiderTrip,
  loadRiderTrip,
  saveRiderTrip,
  type StoredRiderTrip,
} from "@/lib/rider-trip-storage";

interface MapPageShellProps {
  role: string;
  title: string;
  description: string;
  enableDestinationSelection?: boolean;
  showDriverPanel?: boolean;
  showRiderPanel?: boolean;
}

function toLatLng(point?: PaidTrip["pickup"]): [number, number] | null {
  return point ? [point.latitude, point.longitude] : null;
}

export function MapPageShell({
  role,
  title,
  description,
  enableDestinationSelection = false,
  showDriverPanel = false,
  showRiderPanel = false,
}: MapPageShellProps) {
  const [preview, setPreview] = useState<TripPreview | null>(null);
  const [previewLoading, setPreviewLoading] = useState(false);
  const [previewError, setPreviewError] = useState<string | null>(null);
  const [createdTripID, setCreatedTripID] = useState<string | null>(null);
  const [creatingTrip, setCreatingTrip] = useState(false);
  const [createTripError, setCreateTripError] = useState<string | null>(null);
  const [selectedPickup, setSelectedPickup] = useState<[number, number] | null>(null);
  const [selectedDestination, setSelectedDestination] = useState<[number, number] | null>(null);
  const [driverCarType, setDriverCarType] = useState("SEDAN");
  const [restoredPaymentStatus, setRestoredPaymentStatus] =
    useState<StoredRiderTrip["paymentStatus"]>(undefined);
  const [restoredPaymentCheckout, setRestoredPaymentCheckout] =
    useState<Record<string, unknown> | null>(null);
  const [paidMessage, setPaidMessage] =
    useState<Record<string, unknown> | null>(null);
  const userId = useTabUserId();
  const wsRole = showDriverPanel ? "driver" : "rider";
  // Memoized because a new query object makes the WebSocket reconnect.
  const websocketQuery = useMemo((): Record<string, string> => {
    if (wsRole === "driver") {
      return {
        id: userId ?? "driver",
        name: "Driver",
        carType: driverCarType,
        latitude: "24.8949",
        longitude: "91.8687",
      };
    }
    return { id: userId ?? "rider" };
  }, [wsRole, userId, driverCarType]);
  const { status: websocketStatus, lastMessage, sendMessage } =
    useGatewayWebSocket({
      role: wsRole,
      enabled: showDriverPanel || showRiderPanel,
      query: websocketQuery,
    });

  // Ignore messages that belong to an earlier trip.
  const tripMessage =
    createdTripID && lastMessage?.tripId === createdTripID ? lastMessage : null;
  const noDrivers =
    tripMessage?.type === "trip.status" &&
    tripMessage.status === "NO_DRIVERS_AVAILABLE";
  // Kept in state because later messages, such as a reconnect, replace lastMessage.
  // For the driver, a new trip request replaces the finished trip.
  if (lastMessage?.type === "payment.succeeded" && lastMessage !== paidMessage) {
    setPaidMessage(lastMessage);
  } else if (lastMessage?.type === "trip.request" && paidMessage) {
    setPaidMessage(null);
  }
  const paidTrip =
    showDriverPanel && typeof paidMessage?.trip === "object"
      ? (paidMessage.trip as PaidTrip)
      : null;
  // Memoized because a new array makes the map redraw its markers.
  const paidPickup = useMemo(
    () => toLatLng(paidTrip?.pickup),
    [paidTrip],
  );
  const paidDestination = useMemo(
    () => toLatLng(paidTrip?.destination),
    [paidTrip],
  );
  const riderPaid =
    createdTripID !== null && paidMessage?.tripId === createdTripID;
  const livePaymentCheckout =
    tripMessage?.type === "payment.checkout" ? tripMessage : null;
  const paymentCheckout = livePaymentCheckout ?? restoredPaymentCheckout;

  useEffect(() => {
    if (!showRiderPanel) {
      return;
    }
    const stored = loadRiderTrip();
    if (!stored?.preview) {
      return;
    }
    // A paid trip is finished: show the result once, then forget the trip.
    const paid = stored.paymentStatus === "success";
    if (paid) {
      clearRiderTrip();
    }
    queueMicrotask(() => {
      setPreview(stored.preview);
      setSelectedPickup(stored.pickup);
      setSelectedDestination(stored.destination);
      setRestoredPaymentStatus(stored.paymentStatus);
      if (paid) {
        return;
      }
      setCreatedTripID(stored.createdTripID);
      if (stored.checkoutUrl) {
        setRestoredPaymentCheckout({
          checkoutUrl: stored.checkoutUrl,
          fareMinorUnits: stored.fareMinorUnits,
          currencyCode: stored.currencyCode,
        });
      }
    });
  }, [showRiderPanel]);

  useEffect(() => {
    if (
      !showRiderPanel ||
      !preview ||
      !selectedPickup ||
      !selectedDestination ||
      !createdTripID
    ) {
      return;
    }
    if (noDrivers || riderPaid) {
      clearRiderTrip();
      return;
    }
    saveRiderTrip({
      preview,
      pickup: selectedPickup,
      destination: selectedDestination,
      createdTripID,
      checkoutUrl:
        typeof paymentCheckout?.checkoutUrl === "string"
          ? paymentCheckout.checkoutUrl
          : undefined,
      fareMinorUnits:
        typeof paymentCheckout?.fareMinorUnits === "number"
          ? paymentCheckout.fareMinorUnits
          : undefined,
      currencyCode:
        typeof paymentCheckout?.currencyCode === "string"
          ? paymentCheckout.currencyCode
          : undefined,
      paymentStatus: restoredPaymentStatus,
    });
  }, [
    createdTripID,
    noDrivers,
    paymentCheckout,
    preview,
    restoredPaymentStatus,
    riderPaid,
    selectedDestination,
    selectedPickup,
    showRiderPanel,
  ]);

  function answerTrip(tripId: string, answer: "ACCEPT" | "DECLINE") {
    sendMessage({
      type: "trip.answer",
      tripId,
      answer,
    });
  }

  function resetTrip() {
    clearRiderTrip();
    setCreatedTripID(null);
    setRestoredPaymentStatus(undefined);
    setRestoredPaymentCheckout(null);
  }

  async function previewTrip(
    pickup: [number, number],
    destination: [number, number],
  ) {
    setSelectedPickup(pickup);
    setSelectedDestination(destination);
    resetTrip();
    setCreateTripError(null);
    setPreviewLoading(true);
    setPreviewError(null);
    const gatewayUrl =
      process.env.NEXT_PUBLIC_TRIP_GATEWAY_URL ??
      (typeof window === "undefined"
        ? "http://localhost:8081"
        : `${window.location.protocol}//${window.location.hostname}:8081`);

    try {
      const controller = new AbortController();
      const timeout = window.setTimeout(() => controller.abort(), 15000);
      const response = await fetch(`${gatewayUrl.replace(/\/$/, "")}/trip/preview`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          pickup: { latitude: pickup[0], longitude: pickup[1] },
          destination: { latitude: destination[0], longitude: destination[1] },
        }),
        signal: controller.signal,
      });
      window.clearTimeout(timeout);
      if (!response.ok) {
        throw new Error(`Trip preview failed (${response.status})`);
      }
      const data = (await response.json()) as TripPreview;
      setPreview(data);
    } catch (error) {
      setPreview(null);
      setPreviewError(
        error instanceof Error && error.name === "AbortError"
          ? "Trip preview timed out. Check that the API gateway is running."
          : error instanceof TypeError
            ? "Failed to reach the API gateway. Start it on port 8081."
            : error instanceof Error
              ? error.message
              : "Could not load trip preview",
      );
    } finally {
      setPreviewLoading(false);
    }
  }

  async function createTrip(fare: FareOption) {
    if (!preview || !selectedPickup || !selectedDestination) {
      setCreateTripError("Pin a destination before selecting a ride");
      return;
    }

    resetTrip();
    setCreatingTrip(true);
    setCreateTripError(null);
    const gatewayUrl =
      process.env.NEXT_PUBLIC_TRIP_GATEWAY_URL ?? "http://localhost:8081";

    try {
      const response = await fetch(`${gatewayUrl.replace(/\/$/, "")}/trip/create`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          riderId: userId ?? "rider",
          fareId: preview.fareId,
          vehicleType: fare.vehicleType,
          pickup: { latitude: selectedPickup[0], longitude: selectedPickup[1] },
          destination: {
            latitude: selectedDestination[0],
            longitude: selectedDestination[1],
          },
        }),
      });
      if (!response.ok) {
        throw new Error(`Trip creation failed (${response.status})`);
      }
      const data = (await response.json()) as { id: string };
      setCreatedTripID(data.id);
    } catch (error) {
      setCreatedTripID(null);
      setCreateTripError(
        error instanceof Error ? error.message : "Could not create trip",
      );
    } finally {
      setCreatingTrip(false);
    }
  }

  const websocketLabel =
    websocketStatus === "connected"
      ? "Connected"
      : websocketStatus === "connecting"
        ? "Connecting"
        : websocketStatus === "error"
          ? "Connection error"
          : "Disconnected";

  return (
    <main className="flex-1 bg-[var(--bg-canvas)] transition-colors duration-200">
      <div className={`${design.layout.container} py-8 sm:py-10`}>
        <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
          <div>
            <div className={design.presets.pillBadge}>
              <span className="h-1.5 w-1.5 rounded-full bg-emerald-500" aria-hidden="true" />
              {role} view
            </div>
            <h1 className={`mt-3 ${design.typography.h1} text-[var(--text-primary)]`}>
              {title}
            </h1>
            <p className={`mt-1 ${design.typography.bodySm} text-[var(--text-secondary)]`}>
              {description}
            </p>
          </div>

          <Link
            href="/"
            className={`${design.presets.navControl} hover:border-[var(--border-default)] hover:text-[var(--text-primary)]`}
          >
            &larr; Change role
          </Link>
        </div>

        {(showDriverPanel || showRiderPanel) && (
          <div
            className={`${design.presets.pillBadge} mb-4`}
            role="status"
            aria-live="polite"
          >
            <span
              className={`h-2 w-2 rounded-full ${
                websocketStatus === "connected"
                  ? "bg-emerald-500"
                  : websocketStatus === "connecting"
                    ? "animate-pulse bg-amber-500"
                    : "bg-red-500"
              }`}
              aria-hidden="true"
            />
            WebSocket: {websocketLabel}
          </div>
        )}

        <div
          className={
            showDriverPanel || showRiderPanel
              ? "grid grid-cols-1 items-start gap-6 lg:grid-cols-[17rem_minmax(0,1fr)]"
              : ""
          }
        >
          {showDriverPanel && (
            <DriverPanel
              carType={driverCarType}
              onCarTypeChange={setDriverCarType}
              tripRequest={
                lastMessage?.type === "trip.request"
                  ? lastMessage
                  : null
              }
              paidTrip={paidTrip}
              onAnswer={answerTrip}
            />
          )}
          {showRiderPanel && (
            <RiderPanel
              preview={preview}
              loading={previewLoading}
              error={previewError}
              creating={creatingTrip}
              createdTripID={noDrivers ? null : createdTripID}
              createError={createTripError}
              onSelectVehicle={createTrip}
              tripAnswer={
                tripMessage?.type === "trip.answer"
                  ? tripMessage
                  : null
              }
              tripStatus={
                tripMessage?.type === "trip.status"
                  ? tripMessage
                  : null
              }
              paymentCheckout={riderPaid ? null : paymentCheckout}
              paymentStatus={riderPaid ? "success" : restoredPaymentStatus}
            />
          )}
          <RideMap
            enableDestinationSelection={enableDestinationSelection}
            route={showRiderPanel ? preview?.route : null}
            destination={showRiderPanel ? selectedDestination : paidDestination}
            riderPickup={paidPickup}
            onDestinationPin={showRiderPanel ? previewTrip : undefined}
          />
        </div>
      </div>
    </main>
  );
}
