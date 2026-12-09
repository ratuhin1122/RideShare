"use client";

import { useTabUserId } from "@/lib/user-id";

export function TabUserId() {
  const userId = useTabUserId();

  return (
    <div
      className="flex items-center gap-2 rounded-full border border-white/15 bg-white/10 px-3.5 py-1.5 text-xs text-zinc-200"
      title={userId ?? undefined}
    >
      <span className="h-2 w-2 rounded-full bg-emerald-400" aria-hidden="true" />
      <span className="text-zinc-400">User ID</span>
      <span className="font-mono font-medium text-white">
        {userId ? `${userId.slice(0, 8)}...` : "loading..."}
      </span>
    </div>
  );
}
