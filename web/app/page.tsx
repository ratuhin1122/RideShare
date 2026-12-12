import Link from "next/link";
import { design } from "@/config/design";

export default function Home() {
  return (
    <main className="relative isolate -mt-16 flex flex-1 items-center overflow-hidden bg-[var(--bg-canvas)] pt-16 transition-colors duration-200">
      {/* Looping background video (visible across mobile, iPad, and desktop) */}
      <video
        className="pointer-events-none absolute inset-0 z-0 h-full w-full object-cover"
        src="/videos/loginBG.mp4"
        autoPlay
        loop
        muted
        playsInline
        preload="auto"
        disablePictureInPicture
        aria-hidden="true"
      />

      {/* Contrast overlay layer so light/dark text colors stay legible while video shows through */}
      <div className={design.presets.videoOverlay} aria-hidden="true" />

      <div
        className={`relative z-20 ${design.layout.container} ${design.layout.sectionPadding} grid grid-cols-1 items-center gap-12 lg:grid-cols-12`}
      >
        {/* Left column: Role selection / entry */}
        <section className="lg:col-span-6">
          <div className={design.presets.pillBadge}>
            <span className="h-1.5 w-1.5 rounded-full bg-emerald-500" aria-hidden="true" />
            Live tab session active
          </div>

          <h1 className={`mt-5 ${design.typography.display} text-[var(--text-primary)]`}>
            Go anywhere with RideShare
          </h1>
          <p className={`mt-4 max-w-lg ${design.typography.body} text-[var(--text-secondary)]`}>
            Choose how you want to enter this session. Each browser tab runs as
            an independent user so you can test rider and driver flows side by side.
          </p>

          <div className="mt-8 flex flex-col gap-4">
            <Link href="/rider" className={design.presets.primaryAction}>
              <div className="flex items-center gap-4">
                <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-white/15 dark:bg-black/10">
                  <svg
                    className="h-6 w-6"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    aria-hidden="true"
                  >
                    <path d="M12 21s-6-5.33-6-10a6 6 0 1 1 12 0c0 4.67-6 10-6 10Z" />
                    <circle cx="12" cy="11" r="2.5" />
                  </svg>
                </div>
                <div>
                  <div className={design.typography.h2}>I Need a Ride</div>
                  <div className={`${design.typography.bodySm} opacity-75`}>
                    Set pickup &amp; destination, request a trip
                  </div>
                </div>
              </div>
              <svg
                className="h-5 w-5 shrink-0 transition-transform group-hover:translate-x-1"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
              >
                <path d="M5 12h14" />
                <path d="m12 5 7 7-7 7" />
              </svg>
            </Link>

            <Link href="/driver" className={design.presets.secondaryAction}>
              <div className="flex items-center gap-4">
                <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-zinc-200/80 text-zinc-900 dark:bg-zinc-800 dark:text-zinc-100">
                  <svg
                    className="h-6 w-6"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    aria-hidden="true"
                  >
                    <path d="M19 17h2c.6 0 1-.4 1-1v-3c0-.9-.7-1.7-1.5-1.9C18.7 10.6 16 10 16 10s-1.3-1.4-2.2-2.3c-.5-.4-1.1-.7-1.8-.7H5c-.6 0-1.1.4-1.4.9l-1.4 2.9A3.7 3.7 0 0 0 2 12v4c0 .6.4 1 1 1h2" />
                    <circle cx="7" cy="17" r="2" />
                    <path d="M9 17h6" />
                    <circle cx="17" cy="17" r="2" />
                  </svg>
                </div>
                <div>
                  <div className={design.typography.h2}>I Want to Drive</div>
                  <div className={`${design.typography.bodySm} text-[var(--text-secondary)]`}>
                    Go online, accept rides, earn on your route
                  </div>
                </div>
              </div>
              <svg
                className="h-5 w-5 shrink-0 text-[var(--text-muted)] transition-transform group-hover:translate-x-1 group-hover:text-[var(--text-primary)]"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
              >
                <path d="M5 12h14" />
                <path d="m12 5 7 7-7 7" />
              </svg>
            </Link>
          </div>

          <p className={`mt-6 ${design.typography.caption} font-medium text-[var(--text-primary)]`}>
            Open a second browser tab to simulate a rider and driver at the same time.
          </p>
        </section>

        {/* Right column: Stylized Uber-like route preview (light + dark designed) */}
        <section className="lg:col-span-6" aria-hidden="true">
          <div className="relative overflow-hidden rounded-3xl border border-zinc-200 bg-zinc-100 p-6 text-zinc-950 shadow-lg transition-colors duration-200 dark:border-zinc-800 dark:bg-zinc-950 dark:text-white dark:shadow-xl">
            {/* Subtle city grid background */}
            <div
              className="pointer-events-none absolute inset-0 opacity-45 dark:opacity-20"
              style={{
                backgroundImage:
                  "linear-gradient(to right, #d4d4d8 1px, transparent 1px), linear-gradient(to bottom, #d4d4d8 1px, transparent 1px)",
                backgroundSize: "36px 36px",
              }}
            />

            {/* Top status bar */}
            <div className="relative flex items-center justify-between">
              <div className="inline-flex items-center gap-2 rounded-full border border-zinc-200/80 bg-white/95 px-3 py-1.5 text-xs font-medium text-zinc-800 shadow-sm dark:border-white/10 dark:bg-zinc-900/90 dark:text-zinc-200">
                <span className="h-2 w-2 rounded-full bg-emerald-500 dark:bg-emerald-400" />
                Drivers nearby
              </div>
              <div className="rounded-full border border-zinc-200/80 bg-white/95 px-3 py-1.5 text-xs font-medium text-zinc-700 shadow-sm dark:border-white/10 dark:bg-zinc-900/90 dark:text-zinc-300">
                3 min away
              </div>
            </div>

            {/* Stylized map route SVG */}
            <div className="relative my-6 flex h-64 items-center justify-center">
              <svg className="h-full w-full" viewBox="0 0 400 220" fill="none">
                {/* Secondary streets */}
                <path
                  d="M20 60 H380 M20 155 H380 M110 15 V205 M285 15 V205"
                  className="stroke-zinc-300 dark:stroke-zinc-800"
                  strokeWidth="2"
                />
                {/* Route path */}
                <path
                  d="M80 165 C135 165, 145 95, 210 95 C270 95, 270 50, 325 50"
                  className="stroke-zinc-950 dark:stroke-white"
                  strokeWidth="4"
                  strokeLinecap="round"
                />
                {/* Pickup circle */}
                <circle cx="80" cy="165" r="10" fill="#10b981" fillOpacity="0.25" />
                <circle
                  cx="80"
                  cy="165"
                  r="5"
                  fill="#10b981"
                  className="stroke-white dark:stroke-zinc-950"
                  strokeWidth="2"
                />
                {/* Driver car dot */}
                <circle
                  cx="210"
                  cy="95"
                  r="11"
                  className="fill-zinc-950 dark:fill-white"
                />
                <circle
                  cx="210"
                  cy="95"
                  r="4"
                  className="fill-white dark:fill-zinc-950"
                />
                {/* Destination square */}
                <rect
                  x="319"
                  y="44"
                  width="12"
                  height="12"
                  rx="2"
                  className="fill-zinc-950 dark:fill-white"
                />
                <rect
                  x="323"
                  y="48"
                  width="4"
                  height="4"
                  className="fill-white dark:fill-zinc-950"
                />
              </svg>
            </div>

            {/* Bottom trip summary card */}
            <div className="relative rounded-2xl border border-zinc-200/80 bg-white/95 p-4 shadow-sm dark:border-white/10 dark:bg-zinc-900/95">
              <div className="flex items-center justify-between">
                <div>
                  <div className="text-xs uppercase tracking-wider text-zinc-500 dark:text-zinc-400">
                    RideShare X
                  </div>
                  <div className="mt-0.5 text-sm font-semibold text-zinc-950 dark:text-white">
                    Fast pickup • Real-time tracking
                  </div>
                </div>
                <div className="text-right">
                  <div className="text-sm font-semibold text-zinc-950 dark:text-white">
                    Ready
                  </div>
                  <div className="text-xs font-medium text-emerald-600 dark:text-emerald-400">
                    OSRM + WebSocket
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>
      </div>
    </main>
  );
}
