"use client";

import { useSyncExternalStore } from "react";

const STORAGE_KEY = "rideshare_user_id";

function generateUserId(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `user-${Math.random().toString(36).slice(2, 10)}`;
}

/**
 * Returns a random user ID stored in sessionStorage so each browser tab
 * gets its own independent ID that persists across reloads and navigation.
 */
export function getTabUserId(): string | null {
  if (typeof window === "undefined") {
    return null;
  }

  let userId = window.sessionStorage.getItem(STORAGE_KEY);
  if (!userId) {
    userId = generateUserId();
    window.sessionStorage.setItem(STORAGE_KEY, userId);
  }
  return userId;
}

const emptySubscribe = () => () => {};

/**
 * React hook that safely reads the current tab's random user ID on the client
 * without causing SSR hydration mismatches.
 */
export function useTabUserId(): string | null {
  return useSyncExternalStore(emptySubscribe, getTabUserId, () => null);
}
