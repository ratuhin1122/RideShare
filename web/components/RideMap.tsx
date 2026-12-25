"use client";

import "leaflet/dist/leaflet.css";
import { useEffect, useRef, useState } from "react";
import { design } from "@/config/design";

export const SYLHET_CENTER: [number, number] = [24.8949, 91.8687];
const DEFAULT_ZOOM = 13;
const USER_ZOOM = 14;

type LocationStatus = "locating" | "browser" | "fallback";

interface RideMapProps {
  className?: string;
  enableDestinationSelection?: boolean;
  route?: Array<{ latitude: number; longitude: number }> | null;
  destination?: [number, number] | null;
  onDestinationPin?: (pickup: [number, number], destination: [number, number]) => void;
}

export function RideMap({
  className = "h-[460px] sm:h-[540px]",
  enableDestinationSelection = false,
  route = null,
  destination = null,
  onDestinationPin,
}: RideMapProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  // State, not a ref, so a restored trip is drawn once the map has loaded.
  const [readyMap, setReadyMap] = useState<import("leaflet").Map | null>(null);
  const routeLayerRef = useRef<import("leaflet").Polyline | null>(null);
  const pickupRef = useRef<[number, number]>(SYLHET_CENTER);
  const destinationCallbackRef = useRef(onDestinationPin);
  const [status, setStatus] = useState<LocationStatus>("locating");

  useEffect(() => {
    destinationCallbackRef.current = onDestinationPin;
  }, [onDestinationPin]);

  useEffect(() => {
    let cancelled = false;
    let map: import("leaflet").Map | null = null;

    async function initMap() {
      const L = (await import("leaflet")).default;
      if (cancelled || !containerRef.current) {
        return;
      }

      const initializedMap = L.map(containerRef.current).setView(
        SYLHET_CENTER,
        DEFAULT_ZOOM,
      );
      map = initializedMap;

      L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
        attribution:
          '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
        maxZoom: 19,
      }).addTo(initializedMap);

      const marker = L.circleMarker(SYLHET_CENTER, {
        radius: 8,
        color: "#ffffff",
        weight: 3,
        fillColor: "#10b981",
        fillOpacity: 1,
      })
        .addTo(initializedMap)
        .bindPopup("Pickup location (Sylhet fallback)");

      if (enableDestinationSelection) {
        initializedMap.on("click", (event) => {
          const destination: [number, number] = [event.latlng.lat, event.latlng.lng];
          destinationCallbackRef.current?.(pickupRef.current, destination);
        });
      }

      setReadyMap(initializedMap);

      if (!("geolocation" in navigator)) {
        setStatus("fallback");
        return;
      }

      navigator.geolocation.getCurrentPosition(
        (position) => {
          if (cancelled || !map) {
            return;
          }
          const coords: [number, number] = [
            position.coords.latitude,
            position.coords.longitude,
          ];
          pickupRef.current = coords;
          // Keep a restored route in view instead of jumping to the rider.
          if (!routeLayerRef.current) {
            initializedMap.setView(coords, USER_ZOOM);
          }
          marker.setLatLng(coords).setPopupContent("Pickup location");
          setStatus("browser");
        },
        () => {
          if (!cancelled) {
            setStatus("fallback");
          }
        },
        {
          enableHighAccuracy: true,
          timeout: 8000,
          maximumAge: 60000,
        },
      );
    }

    void initMap();

    return () => {
      cancelled = true;
      map?.remove();
      setReadyMap(null);
      routeLayerRef.current = null;
    };
  }, [enableDestinationSelection]);

  useEffect(() => {
    let cancelled = false;
    let marker: import("leaflet").CircleMarker | null = null;

    async function drawDestination() {
      if (!readyMap || !destination) {
        return;
      }
      const L = (await import("leaflet")).default;
      if (cancelled) {
        return;
      }
      marker = L.circleMarker(destination, {
        radius: 8,
        color: "#ffffff",
        weight: 3,
        fillColor: "#3b82f6",
        fillOpacity: 1,
      })
        .addTo(readyMap)
        .bindPopup("Destination")
        .openPopup();
    }

    void drawDestination();
    return () => {
      cancelled = true;
      marker?.remove();
    };
  }, [destination, readyMap]);

  useEffect(() => {
    let cancelled = false;

    async function drawRoute() {
      if (!readyMap) {
        return;
      }
      const L = (await import("leaflet")).default;
      if (cancelled) {
        return;
      }

      if (routeLayerRef.current) {
        routeLayerRef.current.remove();
        routeLayerRef.current = null;
      }
      if (!route?.length) {
        return;
      }

      const points: [number, number][] = route.map((point) => [
        point.latitude,
        point.longitude,
      ]);
      routeLayerRef.current = L.polyline(points, {
        color: "#10b981",
        weight: 5,
        opacity: 0.9,
      }).addTo(readyMap);
      readyMap.fitBounds(routeLayerRef.current.getBounds(), {
        padding: [32, 32],
        maxZoom: 15,
      });
    }

    void drawRoute();
    return () => {
      cancelled = true;
    };
  }, [route, readyMap]);

  const statusLabel =
    status === "browser"
      ? "Centered on your location"
      : status === "fallback"
        ? "Centered on Sylhet (fallback)"
        : "Detecting browser location...";

  return (
    <div className={`${design.presets.surfaceCard} overflow-hidden`}>
      <div className="flex items-center justify-between border-b border-[var(--border-subtle)] px-4 py-3">
        <span className={`${design.typography.bodySm} font-medium text-[var(--text-primary)]`}>
          Live Map
        </span>
        <div className="flex flex-wrap items-center justify-end gap-2">
          {enableDestinationSelection && (
            <span className={`${design.typography.caption} text-[var(--text-secondary)]`}>
              Click the map to pin your destination
            </span>
          )}
          <span className={design.presets.pillBadge}>
            <span
              className={`h-2 w-2 rounded-full ${
                status === "browser" ? "bg-emerald-500" : "bg-amber-500"
              }`}
              aria-hidden="true"
            />
            {statusLabel}
          </span>
        </div>
      </div>

      {/* isolate scopes Leaflet's internal z-index below the sticky header */}
      <div
        ref={containerRef}
        className={`relative isolate w-full bg-[var(--bg-muted)] ${
          enableDestinationSelection ? "cursor-crosshair" : ""
        } ${className}`}
      />
    </div>
  );
}
