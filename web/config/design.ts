/**
 * Central RideShare Design System & Template Configuration.
 * All future pages and components should import tokens and presets from here
 * so typography, colors, spacing, and light/dark surfaces stay consistent.
 */

export const design = {
  colors: {
    light: {
      canvas: "#ffffff",
      header: "#ffffff",
      surface: "#ffffff",
      muted: "#f4f4f5",
      borderSubtle: "#e4e4e7",
      borderDefault: "#d4d4d8",
      textPrimary: "#09090b",
      textSecondary: "#52525b",
      textMuted: "#71717a",
      primaryBg: "#000000",
      primaryText: "#ffffff",
      accent: "#059669",
    },
    dark: {
      canvas: "#09090b",
      header: "transparent",
      surface: "#111113",
      muted: "#18181b",
      borderSubtle: "#27272a",
      borderDefault: "#3f3f46",
      textPrimary: "#fafafa",
      textSecondary: "#a1a1aa",
      textMuted: "#71717a",
      primaryBg: "#ffffff",
      primaryText: "#09090b",
      accent: "#10b981",
    },
  },

  typography: {
    brand: "text-xl font-bold tracking-tight",
    display: "text-4xl font-bold tracking-tight sm:text-5xl",
    h1: "text-3xl font-bold tracking-tight",
    h2: "text-lg font-semibold",
    body: "text-base leading-relaxed",
    bodySm: "text-sm leading-normal",
    caption: "text-xs",
    mono: "font-mono text-xs",
  },

  layout: {
    container: "mx-auto w-full max-w-6xl px-6",
    headerHeight: "h-16",
    sectionPadding: "py-12 lg:py-16",
  },

  radii: {
    card: "rounded-3xl",
    action: "rounded-2xl",
    button: "rounded-xl",
    pill: "rounded-full",
  },

  presets: {
    page: "min-h-full flex flex-col bg-[var(--bg-canvas)] font-sans text-[var(--text-primary)] transition-colors duration-200",
    header:
      "sticky top-0 z-30 border-b border-[var(--border-subtle)] bg-[var(--bg-header)] text-[var(--text-header)] transition-colors duration-200 dark:border-white/10",
    surfaceCard:
      "rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] shadow-sm transition-colors duration-200",
    pillBadge:
      "inline-flex items-center gap-2 rounded-full border border-[var(--border-subtle)] bg-[var(--bg-muted)] px-3 py-1 text-xs font-medium text-[var(--text-secondary)]",
    primaryAction:
      "group flex items-center justify-between rounded-2xl bg-[var(--btn-primary-bg)] p-5 text-[var(--btn-primary-text)] shadow-sm transition-all hover:bg-[var(--btn-primary-hover)]",
    secondaryAction:
      "group flex items-center justify-between rounded-2xl border border-[var(--border-default)] bg-[var(--btn-secondary-bg)] p-5 text-[var(--btn-secondary-text)] transition-all hover:bg-[var(--btn-secondary-hover)]",
    navControl:
      "flex items-center gap-2 rounded-full border border-[var(--border-subtle)] bg-[var(--bg-muted)] px-3.5 py-1.5 text-xs text-[var(--text-secondary)] transition-colors",
    videoOverlay:
      "pointer-events-none absolute inset-0 z-10 bg-gradient-to-br from-white/82 via-white/72 to-white/60 backdrop-blur-[1px] transition-colors duration-200 dark:from-zinc-950/82 dark:via-zinc-950/70 dark:to-zinc-950/55",
  },
} as const;
