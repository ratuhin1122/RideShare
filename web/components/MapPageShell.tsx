import Link from "next/link";
import { DriverPanel } from "@/components/DriverPanel";
import { RideMap } from "@/components/RideMap";
import { design } from "@/config/design";

interface MapPageShellProps {
  role: string;
  title: string;
  description: string;
  enableDestinationSelection?: boolean;
  showDriverPanel?: boolean;
}

export function MapPageShell({
  role,
  title,
  description,
  enableDestinationSelection = false,
  showDriverPanel = false,
}: MapPageShellProps) {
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
            showDriverPanel
              ? "grid grid-cols-1 items-start gap-6 lg:grid-cols-[17rem_minmax(0,1fr)]"
              : ""
          }
        >
          {showDriverPanel && <DriverPanel />}
          <RideMap enableDestinationSelection={enableDestinationSelection} />
        </div>
      </div>
    </main>
  );
}
