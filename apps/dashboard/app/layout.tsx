import { ClerkProvider } from "@clerk/nextjs"
import type { Metadata } from "next"
import "./globals.css"
import { Providers } from "./providers"
import { AppShell } from "@/components/app-shell"

export const dynamic = "force-dynamic"

export const metadata: Metadata = {
  title: "Cove Admin",
  description: "Manage projects, endpoints, events, and deliveries for Cove.",
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <ClerkProvider
      appearance={{
        variables: {
          colorPrimary: "#14b8a6",
          colorBackground: "#141211",
          colorText: "#f6f5f4",
          colorInputBackground: "#0c0b0a",
          colorInputText: "#f6f5f4",
          borderRadius: "0.5rem",
        },
      }}
    >
      <html lang="en" className="h-full">
        <body className="min-h-full">
          <Providers>
            <AppShell>{children}</AppShell>
          </Providers>
        </body>
      </html>
    </ClerkProvider>
  )
}
