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
}

export function RideMap({ className = "h-[460px] sm:h-[540px]" }: RideMapProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const [status, setStatus] = useState<LocationStatus>("locating");

  useEffect(() => {
    let cancelled = false;
    let map: import("leaflet").Map | null = null;

    async function initMap() {
      const L = (await import("leaflet")).default;
      if (cancelled || !containerRef.current) {
        return;
      }

      map = L.map(containerRef.current).setView(SYLHET_CENTER, DEFAULT_ZOOM);

      L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
        attribution:
          '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
        maxZoom: 19,
      }).addTo(map);

      const marker = L.circleMarker(SYLHET_CENTER, {
        radius: 8,
        color: "#ffffff",
        weight: 3,
        fillColor: "#10b981",
        fillOpacity: 1,
      })
        .addTo(map)
        .bindPopup("Sylhet (default center)");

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
          map.setView(coords, USER_ZOOM);
          marker.setLatLng(coords).setPopupContent("Your current location");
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
    };
  }, []);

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

      {/* isolate scopes Leaflet's internal z-index below the sticky header */}
      <div
        ref={containerRef}
        className={`relative isolate w-full bg-[var(--bg-muted)] ${className}`}
      />
    </div>
  );
}
