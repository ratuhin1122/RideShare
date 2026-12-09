import Link from "next/link";

export default function Home() {
  return (
    <main className="flex flex-1 items-center bg-white dark:bg-zinc-950">
      <div className="mx-auto grid w-full max-w-6xl grid-cols-1 items-center gap-12 px-6 py-12 lg:grid-cols-12 lg:py-16">
        {/* Left column: Role selection / entry */}
        <section className="lg:col-span-6">
          <div className="inline-flex items-center gap-2 rounded-full bg-zinc-100 px-3 py-1 text-xs font-medium text-zinc-700 dark:bg-zinc-900 dark:text-zinc-300">
            <span className="h-1.5 w-1.5 rounded-full bg-emerald-500" aria-hidden="true" />
            Live tab session active
          </div>

          <h1 className="mt-5 text-4xl font-bold tracking-tight text-zinc-950 sm:text-5xl dark:text-white">
            Go anywhere with RideShare
          </h1>
          <p className="mt-4 max-w-lg text-base leading-relaxed text-zinc-600 dark:text-zinc-400">
            Choose how you want to enter this session. Each browser tab runs as
            an independent user so you can test rider and driver flows side by side.
          </p>

          <div className="mt-8 flex flex-col gap-4">
            <Link
              href="/rider"
              className="group flex items-center justify-between rounded-2xl bg-black p-5 text-white shadow-sm transition-all hover:bg-zinc-800 dark:bg-white dark:text-black dark:hover:bg-zinc-200"
            >
              <div className="flex items-center gap-4">
                <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-white/10 dark:bg-black/10">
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
                  <div className="text-lg font-semibold">I Need a Ride</div>
                  <div className="text-sm text-zinc-300 dark:text-zinc-600">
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

            <Link
              href="/driver"
              className="group flex items-center justify-between rounded-2xl border border-zinc-200 bg-zinc-50 p-5 text-zinc-950 transition-all hover:border-zinc-300 hover:bg-zinc-100 dark:border-zinc-800 dark:bg-zinc-900 dark:text-white dark:hover:border-zinc-700 dark:hover:bg-zinc-800/80"
            >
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
                  <div className="text-lg font-semibold">I Want to Drive</div>
                  <div className="text-sm text-zinc-600 dark:text-zinc-400">
                    Go online, accept rides, earn on your route
                  </div>
                </div>
              </div>
              <svg
                className="h-5 w-5 shrink-0 text-zinc-500 transition-transform group-hover:translate-x-1 group-hover:text-zinc-950 dark:group-hover:text-white"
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

          <p className="mt-6 text-xs text-zinc-500 dark:text-zinc-500">
            Open a second browser tab to simulate a rider and driver at the same time.
          </p>
        </section>

        {/* Right column: Stylized Uber-like route preview */}
        <section className="lg:col-span-6" aria-hidden="true">
          <div className="relative overflow-hidden rounded-3xl border border-zinc-200 bg-zinc-950 p-6 text-white shadow-xl dark:border-zinc-800">
            {/* Subtle city grid background */}
            <div
              className="pointer-events-none absolute inset-0 opacity-20"
              style={{
                backgroundImage:
                  "linear-gradient(to right, #3f3f46 1px, transparent 1px), linear-gradient(to bottom, #3f3f46 1px, transparent 1px)",
                backgroundSize: "36px 36px",
              }}
            />

            {/* Top status bar */}
            <div className="relative flex items-center justify-between">
              <div className="inline-flex items-center gap-2 rounded-full bg-zinc-900/90 px-3 py-1.5 text-xs font-medium text-zinc-200 ring-1 ring-white/10">
                <span className="h-2 w-2 rounded-full bg-emerald-400" />
                Drivers nearby
              </div>
              <div className="rounded-full bg-zinc-900/90 px-3 py-1.5 text-xs font-medium text-zinc-300 ring-1 ring-white/10">
                3 min away
              </div>
            </div>

            {/* Stylized map route SVG */}
            <div className="relative my-6 flex h-64 items-center justify-center">
              <svg
                className="h-full w-full"
                viewBox="0 0 400 220"
                fill="none"
              >
                {/* Secondary streets */}
                <path
                  d="M20 60 H380 M20 155 H380 M110 15 V205 M285 15 V205"
                  stroke="#27272a"
                  strokeWidth="2"
                />
                {/* Route path */}
                <path
                  d="M80 165 C135 165, 145 95, 210 95 C270 95, 270 50, 325 50"
                  stroke="#ffffff"
                  strokeWidth="4"
                  strokeLinecap="round"
                />
                {/* Pickup circle */}
                <circle cx="80" cy="165" r="10" fill="#10b981" fillOpacity="0.25" />
                <circle cx="80" cy="165" r="5" fill="#10b981" stroke="#ffffff" strokeWidth="2" />
                {/* Driver car dot */}
                <circle cx="210" cy="95" r="11" fill="#ffffff" />
                <circle cx="210" cy="95" r="4" fill="#09090b" />
                {/* Destination square */}
                <rect x="319" y="44" width="12" height="12" rx="2" fill="#ffffff" />
                <rect x="323" y="48" width="4" height="4" fill="#09090b" />
              </svg>
            </div>

            {/* Bottom trip summary card */}
            <div className="relative rounded-2xl bg-zinc-900/95 p-4 ring-1 ring-white/10">
              <div className="flex items-center justify-between">
                <div>
                  <div className="text-xs uppercase tracking-wider text-zinc-400">
                    RideShare X
                  </div>
                  <div className="mt-0.5 text-sm font-semibold text-white">
                    Fast pickup • Real-time tracking
                  </div>
                </div>
                <div className="text-right">
                  <div className="text-sm font-semibold text-white">Ready</div>
                  <div className="text-xs text-emerald-400">OSRM + WebSocket</div>
                </div>
              </div>
            </div>
          </div>
        </section>
      </div>
    </main>
  );
}
