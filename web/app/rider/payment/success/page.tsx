"use client";

import Link from "next/link";
import { useEffect } from "react";
import { setRiderPaymentStatus } from "@/lib/rider-trip-storage";
import { design } from "@/config/design";

export default function RiderPaymentSuccessPage() {
  useEffect(() => {
    setRiderPaymentStatus("success");
  }, []);

  return (
    <main className="flex-1 bg-[var(--bg-canvas)] transition-colors duration-200">
      <div className={`${design.layout.container} flex min-h-[70vh] items-center justify-center py-12`}>
        <section className={`${design.presets.surfaceCard} w-full max-w-md p-8 text-center`}>
          <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-emerald-500/15 text-emerald-600">
            <svg
              className="h-6 w-6"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              aria-hidden="true"
            >
              <path d="m5 12 4 4L19 6" />
            </svg>
          </div>
          <h1 className={`mt-5 ${design.typography.h1} text-[var(--text-primary)]`}>
            Payment successful
          </h1>
          <p className={`mt-2 ${design.typography.bodySm} text-[var(--text-secondary)]`}>
            Your rider trip has been restored.
          </p>
          <Link
            href="/rider"
            className={`${design.presets.primaryAction} mt-6 justify-center py-3 text-sm`}
          >
            Return to rider
          </Link>
        </section>
      </div>
    </main>
  );
}
