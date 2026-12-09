"use client";

import { useTabUserId } from "@/lib/user-id";

export function TabUserId() {
  const userId = useTabUserId();

  return (
    <div className="rounded-full border border-zinc-200 bg-zinc-50 px-3 py-1 font-mono text-xs text-zinc-700 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-300">
      User ID: {userId ?? "loading..."}
    </div>
  );
}
