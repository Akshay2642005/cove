import { ClerkProvider } from "@clerk/nextjs"
import type { Metadata } from "next"
import { Geist_Mono, JetBrains_Mono } from "next/font/google"
import "./globals.css"
import { Providers } from "./providers"
import { AppShell } from "@/components/app-shell"
import { ThemeScript } from "@/components/theme-script"

export const dynamic = "force-dynamic"

export const metadata: Metadata = {
  title: "Cove Admin",
  description: "Manage projects, endpoints, events, and deliveries for Cove.",
}

const jetbrainsMono = JetBrains_Mono({
  subsets: ["latin"],
  weight: ["400", "500", "600"],
  variable: "--font-inter",
  display: "swap",
})

const geistMono = Geist_Mono({
  subsets: ["latin"],
  weight: ["400", "500"],
  variable: "--font-geist-mono",
  display: "swap",
})

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <ClerkProvider
      appearance={{
        variables: {
          colorPrimary: "#127267",
          colorBackground: "#161614",
          colorText: "#EDEDEA",
          colorInputBackground: "#0B0B0A",
          colorInputText: "#EDEDEA",
          borderRadius: "6px",
        },
      }}
    >
      <html lang="en" className={`${jetbrainsMono.variable} ${geistMono.variable} h-full`} suppressHydrationWarning>
        <head>
          <ThemeScript />
        </head>
        <body className="min-h-full">
          <Providers>
            <AppShell>{children}</AppShell>
          </Providers>
        </body>
      </html>
    </ClerkProvider>
  )
}
