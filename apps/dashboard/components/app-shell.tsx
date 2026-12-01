"use client"

import { UserButton, useUser } from "@clerk/nextjs"
import type { DataList, Project } from "@cove/api-client"
import { useQuery } from "@tanstack/react-query"
import {
  Activity,
  ChevronsUpDown,
  Gauge,
  KeyRound,
  LayoutGrid,
  Link2,
  Menu,
  PanelLeft,
  RotateCcw,
  Search,
  Settings,
  Timer,
  Truck,
} from "lucide-react"
import Link from "next/link"
import { usePathname } from "next/navigation"
import { useEffect, useState, type ReactNode } from "react"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
  Sheet,
  SheetContent,
  SheetTitle,
} from "@cove/ui"
import { cn } from "@cove/ui/lib/utils"
import { CommandPalette } from "@/components/command-palette"
import { ThemeToggle } from "@/components/theme-toggle"
import { useApi } from "@/lib/api"

interface NavItem {
  label: string
  href: string
  icon: typeof LayoutGrid
  exact?: boolean
}

function primaryNav(projectId?: string): NavItem[] {
  if (!projectId) {
    return [
      { label: "Projects", href: "/projects", icon: LayoutGrid },
      { label: "Settings", href: "/settings", icon: Settings },
    ]
  }
  const base = `/projects/${projectId}`
  return [
    { label: "Overview", href: base, icon: LayoutGrid, exact: true },
    { label: "Deliveries", href: `${base}/deliveries`, icon: Truck },
    { label: "Endpoints", href: `${base}/endpoints`, icon: Link2 },
  ]
}

function secondaryNav(projectId?: string): NavItem[] {
  if (!projectId) return []
  const base = `/projects/${projectId}`
  return [
    { label: "Events", href: `${base}/events`, icon: Activity },
    { label: "API keys", href: `${base}/api-keys`, icon: KeyRound },
  ]
}

const views = [
  { label: "Needs replay", icon: RotateCcw, query: "status=failed" },
  { label: "Retrying", icon: Timer, query: "status=retry_scheduled" },
  { label: "Slow endpoints", icon: Gauge, query: "sort=p95" },
]

function isActive(pathname: string, item: NavItem) {
  return item.exact ? pathname === item.href : pathname === item.href || pathname.startsWith(`${item.href}/`)
}

function SidebarContent({
  projectId,
  projectName,
  projects,
  pathname,
  onOpenSearch,
  onNavigate,
}: {
  projectId?: string
  projectName?: string
  projects: Project[]
  pathname: string
  onOpenSearch: () => void
  onNavigate?: () => void
}) {
  const { user } = useUser()
  const initial = (projectName ?? "Cove").slice(0, 1).toUpperCase()

  return (
    <div className="flex h-full flex-col gap-3.5">
      <div className="flex items-center gap-1">
        <DropdownMenu>
          <DropdownMenuTrigger className="flex min-w-0 flex-1 items-center gap-2 rounded-[6px] px-2 py-1.5 text-left transition-colors hover:bg-muted focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none">
            <span className="grid size-5 shrink-0 place-items-center rounded-[5px] bg-primary text-[10px] font-semibold text-primary-foreground">
              {initial}
            </span>
            <span className="truncate text-[13px] font-medium">{projectName ?? "All projects"}</span>
            <ChevronsUpDown className="ml-auto size-3.5 shrink-0 text-muted-foreground" />
          </DropdownMenuTrigger>
          <DropdownMenuContent align="start" className="w-[200px]">
            <DropdownMenuGroup>
              <DropdownMenuLabel>Projects</DropdownMenuLabel>
            </DropdownMenuGroup>
            {projects.map((project) => (
              <DropdownMenuItem
                key={project.id}
                render={<Link href={`/projects/${project.id}`} onClick={onNavigate} />}
              >
                <span className="truncate">{project.name}</span>
                {project.id === projectId ? (
                  <span className="ml-auto font-mono text-[10px] text-muted-foreground">current</span>
                ) : null}
              </DropdownMenuItem>
            ))}
            <DropdownMenuSeparator />
            <DropdownMenuItem render={<Link href="/projects" onClick={onNavigate} />}>
              <PanelLeft className="size-3.5" />
              All projects
            </DropdownMenuItem>
            <DropdownMenuItem render={<Link href="/settings" onClick={onNavigate} />}>
              <Settings className="size-3.5" />
              Settings
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      <button
        type="button"
        onClick={onOpenSearch}
        className="flex w-full items-center gap-2 rounded-[6px] border border-border bg-card px-2 py-1.5 text-xs text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
      >
        <Search className="size-3.5 shrink-0" />
        <span className="flex-1 text-left">Search</span>
        <kbd className="rounded-[3px] border border-border px-1 font-mono text-[10px]">⌘K</kbd>
      </button>

      <nav className="flex flex-col gap-1">
        {primaryNav(projectId).map((item) => {
          const active = isActive(pathname, item)
          return (
            <Link
              key={item.href}
              href={item.href}
              onClick={onNavigate}
              aria-current={active ? "page" : undefined}
              className={cn(
                "flex items-center gap-2 rounded-[6px] px-2 py-[5px] text-[13px] font-medium transition-colors",
                active
                  ? "bg-muted text-foreground"
                  : "text-muted-foreground hover:bg-muted hover:text-foreground",
              )}
            >
              <item.icon className="size-3.5 shrink-0" />
              {item.label}
            </Link>
          )
        })}
      </nav>

      {projectId ? (
        <div className="flex flex-col gap-1">
          <span className="px-2 pb-1 text-xs text-muted-foreground">Views</span>
          {views.map((view) => (
            <Link
              key={view.label}
              href={`/projects/${projectId}/${view.query.startsWith("sort") ? "endpoints" : "deliveries"}?${view.query}`}
              onClick={onNavigate}
              className="flex items-center gap-2 rounded-[6px] px-2 py-[5px] text-[13px] text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
            >
              <view.icon className="size-3.5 shrink-0" />
              {view.label}
            </Link>
          ))}
        </div>
      ) : null}

      {projectId ? (
        <div className="flex flex-col gap-1 border-t border-border pt-2.5">
          {secondaryNav(projectId).map((item) => {
            const active = isActive(pathname, item)
            return (
              <Link
                key={item.href}
                href={item.href}
                onClick={onNavigate}
                aria-current={active ? "page" : undefined}
                className={cn(
                  "flex items-center gap-2 rounded-[6px] px-2 py-[5px] text-[13px] font-medium transition-colors",
                  active
                    ? "bg-muted text-foreground"
                    : "text-muted-foreground hover:bg-muted hover:text-foreground",
                )}
              >
                <item.icon className="size-3.5 shrink-0" />
                {item.label}
              </Link>
            )
          })}
        </div>
      ) : null}

      <div className="mt-auto flex items-center gap-2 border-t border-border pt-2.5">
        <UserButton appearance={{ elements: { avatarBox: "size-5" } }} />
        <div className="min-w-0 flex-1">
          <p className="truncate text-xs font-medium">
            {user?.fullName ?? user?.primaryEmailAddress?.emailAddress ?? "Account"}
          </p>
        </div>
        <ThemeToggle />
      </div>
    </div>
  )
}

export function AppShell({ children }: { children: ReactNode }) {
  const pathname = usePathname()
  const { client } = useApi()
  const [searchOpen, setSearchOpen] = useState(false)
  const [mobileOpen, setMobileOpen] = useState(false)

  const match = pathname.match(/^\/projects\/([^/]+)/)
  const projectId = match?.[1]

  const projects = useQuery<DataList<Project>>({
    queryKey: ["projects"],
    queryFn: async () => (await client.projects.list()) ?? { data: [] },
  })

  const project = useQuery({
    queryKey: ["project", projectId],
    queryFn: () => client.projects.get(projectId as string),
    enabled: Boolean(projectId),
  })

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault()
        setSearchOpen((open) => !open)
      }
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [])

  if (pathname.startsWith("/sign-in") || pathname.startsWith("/sign-up")) {
    return <>{children}</>
  }

  const sidebarProps = {
    projectId,
    projectName: project.data?.name,
    projects: projects.data?.data ?? [],
    pathname,
    onOpenSearch: () => setSearchOpen(true),
  }

  return (
    <div className="flex h-svh flex-col overflow-hidden bg-background md:flex-row">
      <aside className="hidden w-[220px] shrink-0 flex-col overflow-y-auto p-2.5 md:flex">
        <SidebarContent {...sidebarProps} />
      </aside>

      <div className="flex min-h-0 min-w-0 flex-1 flex-col px-2 pb-2 md:py-2 md:pr-2 md:pl-0">
        <header className="flex items-center justify-between py-2 md:hidden">
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={() => setMobileOpen(true)}
              aria-label="Open navigation"
              className="grid size-7 place-items-center rounded-[6px] text-muted-foreground hover:bg-muted hover:text-foreground"
            >
              <Menu className="size-4" />
            </button>
            <span className="font-wordmark text-[13px] tracking-tight">cove</span>
          </div>
          <div className="flex items-center gap-2">
            <ThemeToggle />
            <UserButton appearance={{ elements: { avatarBox: "size-6" } }} />
          </div>
        </header>

        <main className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-border bg-surface">
          <div className="min-h-0 flex-1 overflow-y-auto">{children}</div>
        </main>
      </div>

      <Sheet open={mobileOpen} onOpenChange={setMobileOpen}>
        <SheetContent side="left" className="w-[240px] bg-background p-2.5">
          <SheetTitle className="sr-only">Navigation</SheetTitle>
          <SidebarContent {...sidebarProps} onNavigate={() => setMobileOpen(false)} />
        </SheetContent>
      </Sheet>

      {searchOpen ? (
        <CommandPalette
          projectId={projectId}
          projects={projects.data?.data ?? []}
          onClose={() => setSearchOpen(false)}
        />
      ) : null}
    </div>
  )
}
