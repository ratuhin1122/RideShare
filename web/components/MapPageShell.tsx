"use client";

import { useState } from "react";
import Link from "next/link";
import { DriverPanel } from "@/components/DriverPanel";
import { RideMap } from "@/components/RideMap";
import { RiderPanel, type TripPreview } from "@/components/RiderPanel";
import { design } from "@/config/design";

interface MapPageShellProps {
  role: string;
  title: string;
  description: string;
  enableDestinationSelection?: boolean;
  showDriverPanel?: boolean;
  showRiderPanel?: boolean;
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

  async function previewTrip(
    pickup: [number, number],
    destination: [number, number],
  ) {
    setPreviewLoading(true);
    setPreviewError(null);
    const gatewayUrl =
      process.env.NEXT_PUBLIC_TRIP_GATEWAY_URL ?? "http://localhost:8081";

    try {
      const response = await fetch(`${gatewayUrl.replace(/\/$/, "")}/trip/preview`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          pickup: { latitude: pickup[0], longitude: pickup[1] },
          destination: { latitude: destination[0], longitude: destination[1] },
        }),
      });
      if (!response.ok) {
        throw new Error(`Trip preview failed (${response.status})`);
      }
      const data = (await response.json()) as TripPreview;
      setPreview(data);
    } catch (error) {
      setPreview(null);
      setPreviewError(
        error instanceof Error ? error.message : "Could not load trip preview",
      );
    } finally {
      setPreviewLoading(false);
    }
  }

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

        <div
          className={
            showDriverPanel || showRiderPanel
              ? "grid grid-cols-1 items-start gap-6 lg:grid-cols-[17rem_minmax(0,1fr)]"
              : ""
          }
        >
          {showDriverPanel && <DriverPanel />}
          {showRiderPanel && (
            <RiderPanel
              preview={preview}
              loading={previewLoading}
              error={previewError}
            />
          )}
          <RideMap
            enableDestinationSelection={enableDestinationSelection}
            route={showRiderPanel ? preview?.route : null}
            onDestinationPin={showRiderPanel ? previewTrip : undefined}
          />
        </div>
      </div>
    </main>
  );
}
