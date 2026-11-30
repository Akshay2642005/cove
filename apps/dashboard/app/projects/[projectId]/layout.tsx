"use client"

import { useQuery } from "@tanstack/react-query"
import Link from "next/link"
import { useParams, usePathname } from "next/navigation"
import { CopyButton } from "@/components/copy-button"
import { ErrorState } from "@/components/states"
import { useApi } from "@/lib/api"
import { shortId } from "@/lib/format"
import { cn } from "@cove/ui/lib/utils"

const tabs = [
  { segment: "endpoints", label: "Endpoints" },
  { segment: "events", label: "Events" },
  { segment: "deliveries", label: "Deliveries" },
  { segment: "api-keys", label: "API keys" },
]

export default function ProjectLayout({ children }: { children: React.ReactNode }) {
  const params = useParams<{ projectId: string }>()
  const projectId = params.projectId
  const pathname = usePathname()
  const { client } = useApi()

  const project = useQuery({
    queryKey: ["project", projectId],
    queryFn: () => client.projects.get(projectId),
    enabled: Boolean(projectId),
  })

  return (
    <div>
      <div className="mb-6">
        <Link
          href="/projects"
          className="font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase hover:text-foreground"
        >
          Projects
        </Link>
        <div className="mt-2 flex flex-wrap items-center gap-3">
          <h1 className="font-heading text-2xl tracking-tight">
            {project.data?.name ?? (project.isLoading ? "Loading..." : "Project")}
          </h1>
          <CopyButton value={projectId} label={shortId(projectId)} />
        </div>
      </div>

      {project.error ? (
        <ErrorState
          message={project.error instanceof Error ? project.error.message : "Project not found"}
          onRetry={() => project.refetch()}
        />
      ) : null}

      <div className="mb-6 flex gap-1 overflow-x-auto border-b border-border">
        {tabs.map((tab) => {
          const href = `/projects/${projectId}/${tab.segment}`
          const active = pathname.startsWith(href)
          return (
            <Link
              key={tab.segment}
              href={href}
              className={cn(
                "-mb-px border-b-2 border-transparent px-3 py-2 text-sm text-muted-foreground transition-colors hover:text-foreground",
                active && "border-primary text-foreground",
              )}
            >
              {tab.label}
            </Link>
          )
        })}
      </div>

      {children}
    </div>
  )
}
