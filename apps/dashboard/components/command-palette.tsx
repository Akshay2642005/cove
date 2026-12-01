"use client"

import type { Project } from "@cove/api-client"
import { Search } from "lucide-react"
import { useRouter } from "next/navigation"
import { useMemo, useRef, useState } from "react"
import { Dialog, DialogContent, DialogTitle } from "@cove/ui"
import { cn } from "@cove/ui/lib/utils"

interface PaletteItem {
  label: string
  hint: string
  href: string
}

function staticRoutes(projectId?: string): PaletteItem[] {
  const routes: PaletteItem[] = [{ label: "Projects", hint: "Page", href: "/projects" }]
  if (projectId) {
    routes.push(
      { label: "Overview", hint: "Page", href: `/projects/${projectId}` },
      { label: "Deliveries", hint: "Page", href: `/projects/${projectId}/deliveries` },
      { label: "Endpoints", hint: "Page", href: `/projects/${projectId}/endpoints` },
      { label: "Events", hint: "Page", href: `/projects/${projectId}/events` },
      { label: "API keys", hint: "Page", href: `/projects/${projectId}/api-keys` },
    )
  }
  routes.push({ label: "Settings", hint: "Page", href: "/settings" })
  return routes
}

/**
 * Mounted only while open, so the query resets on every open without effects.
 */
export function CommandPalette({
  projectId,
  projects,
  onClose,
}: {
  projectId?: string
  projects: Project[]
  onClose: () => void
}) {
  const router = useRouter()
  const [query, setQuery] = useState("")
  const [active, setActive] = useState(0)
  const inputRef = useRef<HTMLInputElement>(null)

  const items = useMemo(() => {
    const projectItems: PaletteItem[] = projects.map((project) => ({
      label: project.name,
      hint: "Project",
      href: `/projects/${project.id}`,
    }))
    const all = [...staticRoutes(projectId), ...projectItems]
    const needle = query.trim().toLowerCase()
    let result = needle ? all.filter((item) => item.label.toLowerCase().includes(needle)) : all

    const trimmed = query.trim()
    if (projectId && trimmed.length >= 8) {
      result = [
        ...result,
        { label: `Delivery ${trimmed}`, hint: "Delivery", href: `/projects/${projectId}/deliveries/${trimmed}` },
        { label: `Event ${trimmed}`, hint: "Event", href: `/projects/${projectId}/events/${trimmed}` },
      ]
    }
    return result
  }, [projectId, projects, query])

  function select(item: PaletteItem | undefined) {
    if (!item) return
    onClose()
    router.push(item.href)
  }

  return (
    <Dialog open onOpenChange={(next) => (next ? undefined : onClose())}>
      <DialogContent
        showCloseButton={false}
        className="top-[12vh] max-w-lg translate-y-0 gap-0 p-0 text-[1.1em]"
        aria-describedby={undefined}
      >
        <DialogTitle className="sr-only">Search</DialogTitle>
        <div className="flex items-center gap-2 border-b border-border px-3 py-2.5">
          <Search className="size-3.5 shrink-0 text-muted-foreground" />
          <input
            ref={inputRef}
            autoFocus
            value={query}
            onChange={(event) => {
              setQuery(event.target.value)
              setActive(0)
            }}
            onKeyDown={(event) => {
              if (event.key === "ArrowDown") {
                event.preventDefault()
                setActive((current) => Math.min(current + 1, items.length - 1))
              } else if (event.key === "ArrowUp") {
                event.preventDefault()
                setActive((current) => Math.max(current - 1, 0))
              } else if (event.key === "Enter") {
                event.preventDefault()
                select(items[active])
              }
            }}
            placeholder="Search projects and pages"
            className="w-full bg-transparent text-[13px] outline-none placeholder:text-muted-foreground"
          />
        </div>
        <div className="max-h-72 overflow-y-auto p-1">
          {items.length === 0 ? (
            <p className="px-2 py-6 text-center text-xs text-muted-foreground">No results</p>
          ) : (
            items.map((item, index) => (
              <button
                key={`${item.hint}-${item.href}`}
                type="button"
                onMouseEnter={() => setActive(index)}
                onClick={() => select(item)}
                className={cn(
                  "flex w-full items-center gap-2 rounded-[6px] px-2 py-1.5 text-left text-[13px]",
                  index === active ? "bg-muted text-foreground" : "text-muted-foreground",
                )}
              >
                <span className="truncate">{item.label}</span>
                <span className="ml-auto font-mono text-[10px] text-muted-foreground">{item.hint}</span>
              </button>
            ))
          )}
        </div>
      </DialogContent>
    </Dialog>
  )
}
