import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import Link from "next/link";
import { TabUserId } from "@/components/TabUserId";
import { ThemeToggle } from "@/components/ThemeToggle";
import { design } from "@/config/design";
import "./globals.css";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "RideShare",
  description: "Uber-like ride-sharing learning app",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="en"
      suppressHydrationWarning
      className={`${geistSans.variable} ${geistMono.variable} dark h-full antialiased`}
    >
      <body className={design.presets.page}>
        <header className={design.presets.header}>
          <div
            className={`${design.layout.container} flex ${design.layout.headerHeight} items-center justify-between gap-4`}
          >
            <Link href="/" className={design.typography.brand}>
              RideShare
            </Link>
            <div className="flex items-center gap-2.5">
              <ThemeToggle />
              <TabUserId />
            </div>
          </div>
        </header>
        {children}
      </body>
    </html>
  );
}
