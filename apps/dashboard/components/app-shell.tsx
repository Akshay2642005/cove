"use client"

import { UserButton, useUser } from "@clerk/nextjs"
import { FolderKanban, Settings, Webhook } from "lucide-react"
import Link from "next/link"
import { usePathname } from "next/navigation"
import type { ReactNode } from "react"
import { cn } from "@cove/ui/lib/utils"
import { Badge } from "@cove/ui"

const nav = [
  { href: "/projects", label: "Projects", icon: FolderKanban },
  { href: "/settings", label: "Settings", icon: Settings },
]

export function AppShell({ children }: { children: ReactNode }) {
  const pathname = usePathname()
  const { user } = useUser()

  if (pathname.startsWith("/sign-in") || pathname.startsWith("/sign-up")) {
    return <>{children}</>
  }

  return (
    <div className="min-h-svh">
      <aside className="fixed inset-y-0 left-0 z-30 hidden w-60 flex-col border-r border-sidebar-border bg-sidebar md:flex">
        <Link href="/projects" className="flex items-center gap-2.5 px-5 py-5">
          <span className="grid size-7 place-items-center rounded-md bg-primary text-primary-foreground">
            <Webhook className="size-4" />
          </span>
          <span className="font-heading text-lg tracking-tight">cove</span>
          <Badge variant="mono" className="ml-auto text-[10px]">
            admin
          </Badge>
        </Link>

        <nav className="flex flex-col gap-0.5 px-3 py-2">
          {nav.map((item) => {
            const active = pathname === item.href || pathname.startsWith(`${item.href}/`)
            return (
              <Link
                key={item.href}
                href={item.href}
                className={cn(
                  "flex items-center gap-2.5 rounded-md px-2.5 py-2 text-sm text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-foreground",
                  active && "bg-sidebar-accent text-foreground",
                )}
              >
                <item.icon className="size-4" />
                {item.label}
              </Link>
            )
          })}
        </nav>

        <div className="mt-auto border-t border-sidebar-border p-4">
          <div className="flex items-center gap-3">
            <UserButton />
            <div className="min-w-0">
              <p className="truncate text-sm font-medium">
                {user?.fullName ?? user?.primaryEmailAddress?.emailAddress ?? "Account"}
              </p>
              <p className="truncate text-xs text-muted-foreground">Signed in with Clerk</p>
            </div>
          </div>
        </div>
      </aside>

      <div className="md:pl-60">
        <header className="sticky top-0 z-20 flex h-14 items-center justify-between border-b border-border bg-background/85 px-4 backdrop-blur md:hidden">
          <Link href="/projects" className="flex items-center gap-2">
            <span className="grid size-6 place-items-center rounded-md bg-primary text-primary-foreground">
              <Webhook className="size-3.5" />
            </span>
            <span className="font-heading">cove</span>
          </Link>
          <div className="flex items-center gap-3">
            <Link href="/projects" className="text-sm text-muted-foreground">
              Projects
            </Link>
            <Link href="/settings" className="text-sm text-muted-foreground">
              Settings
            </Link>
            <UserButton />
          </div>
        </header>

        <main className="mx-auto w-full max-w-6xl px-4 py-8 md:px-8 md:py-10">{children}</main>
      </div>
    </div>
  )
}
