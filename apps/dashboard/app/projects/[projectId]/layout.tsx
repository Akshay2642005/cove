"use client"

import { useQuery } from "@tanstack/react-query"
import { useParams } from "next/navigation"
import { ErrorState } from "@/components/states"
import { useApi } from "@/lib/api"

export default function ProjectLayout({ children }: { children: React.ReactNode }) {
  const params = useParams<{ projectId: string }>()
  const projectId = params.projectId
  const { client } = useApi()

  // The shell renders the project name in the switcher from the same query key,
  // so this call is shared and does not fan out.
  const project = useQuery({
    queryKey: ["project", projectId],
    queryFn: () => client.projects.get(projectId),
    enabled: Boolean(projectId),
  })

  if (project.error) {
    return (
      <div className="px-6 py-5">
        <ErrorState
          message={project.error instanceof Error ? project.error.message : "Project not found"}
          onRetry={() => project.refetch()}
        />
      </div>
    )
  }

  return <div className="px-6 py-5">{children}</div>
}
