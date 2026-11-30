import React from "react";
import type { Metadata, Viewport } from "next";
import { Chivo_Mono } from "next/font/google";
import "./globals.css";
import { Header } from "@/app/components/header";
import { Footer } from "@/app/components/footer";
import { ViewportFrame } from "@/app/components/viewport-frame";

const chivoMono = Chivo_Mono({
  variable: "--font-chivo-mono",
  subsets: ["latin"],
  display: "swap",
});

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#f6f1e5" },
    { media: "(prefers-color-scheme: dark)", color: "#0c0b0a" },
  ],
};
export const metadata: Metadata = {
  title: "Cove — Webhook delivery infrastructure",
  description:
    "Reliable, developer-first webhook delivery. Publish events over a signed API and deliver them to your endpoints with at-least-once guarantees, retries, HMAC-SHA256 signatures, and replay.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html
      lang="en"
      suppressHydrationWarning
      className={`${chivoMono.variable} h-full antialiased`}
    >
      <body className="flex min-h-full flex-col">
        <ViewportFrame />
        <Header />
        <main className="flex-1">
          <div className="rail mx-auto flex w-full max-w-[1280px] flex-1 flex-col">
            {children}
          </div>
        </main>
        <Footer />
      </body>
    </html>
  );
}
