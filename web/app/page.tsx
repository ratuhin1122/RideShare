import Link from "next/link";

export default function Home() {
  return (
    <main className="flex flex-1 flex-col items-center justify-center px-6 py-16">
      <div className="w-full max-w-md rounded-2xl border border-zinc-200 bg-white p-8 text-center shadow-sm dark:border-zinc-800 dark:bg-zinc-900">
        <h1 className="text-3xl font-bold tracking-tight">RideShare</h1>
        <p className="mt-2 text-sm text-zinc-600 dark:text-zinc-400">
          Choose how you want to continue in this tab.
        </p>

        <div className="mt-8 flex flex-col gap-3">
          <Link
            href="/rider"
            className="flex h-12 items-center justify-center rounded-lg bg-zinc-900 px-5 text-base font-medium text-white transition-colors hover:bg-zinc-700 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-zinc-300"
          >
            I Need a Ride
          </Link>
          <Link
            href="/driver"
            className="flex h-12 items-center justify-center rounded-lg border border-zinc-300 bg-white px-5 text-base font-medium text-zinc-900 transition-colors hover:bg-zinc-100 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-100 dark:hover:bg-zinc-700"
          >
            I Want to Drive
          </Link>
        </div>
      </div>
    </main>
  );
}
