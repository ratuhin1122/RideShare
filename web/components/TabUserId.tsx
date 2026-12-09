"use client";

import { design } from "@/config/design";
import { useTabUserId } from "@/lib/user-id";

export function TabUserId() {
  const userId = useTabUserId();

  return (
    <div
      className={design.presets.navControl}
      title={userId ?? undefined}
    >
      <span className="h-2 w-2 rounded-full bg-emerald-500" aria-hidden="true" />
      <span className="text-[var(--text-muted)]">User ID</span>
      <span className={`${design.typography.mono} font-medium text-[var(--text-primary)]`}>
        {userId ? `${userId.slice(0, 8)}...` : "loading..."}
      </span>
    </div>
  );
}
