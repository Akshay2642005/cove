"use client"

import { ApiError, type DataList, type Project } from "@cove/api-client"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ArrowRight, FolderKanban, Plus } from "lucide-react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { useState } from "react"
import { Button } from "@cove/ui"
import { CopyButton } from "@/components/copy-button"
import { Field, inputClass } from "@/components/form"
import { Modal } from "@/components/modal"
import { PageHeader } from "@/components/page-header"
import { EmptyState, ErrorState, LoadingRows } from "@/components/states"
import { useApi } from "@/lib/api"
import { formatDate, shortId } from "@/lib/format"

export default function ProjectsPage() {
  const { client } = useApi()
  const router = useRouter()
  const queryClient = useQueryClient()
  const [open, setOpen] = useState(false)
  const [name, setName] = useState("")

  const projects = useQuery<DataList<Project>>({
    queryKey: ["projects"],
    queryFn: async () => {
      const result = await client.projects.list()
      return result ?? { data: [] }
    },
  })

  const create = useMutation({
    mutationFn: () => client.projects.create({ name: name.trim() }),
    onSuccess: (project) => {
      setName("")
      setOpen(false)
      queryClient.invalidateQueries({ queryKey: ["projects"] })
      router.push(`/projects/${project.id}/endpoints`)
    },
  })

  const createError = create.error instanceof ApiError ? create.error.message : null

  return (
    <div className="px-6 py-5">
      <PageHeader
        eyebrow="Workspace"
        title="Projects"
        description="Each project owns its endpoints, subscriptions, events, API keys, and delivery history."
        actions={
          <Button onClick={() => setOpen(true)} size="sm">
            <Plus /> New project
          </Button>
        }
      />

      {projects.isLoading ? <LoadingRows rows={4} /> : null}
      {projects.error ? (
        <ErrorState
          message={projects.error instanceof Error ? projects.error.message : "Failed to load projects"}
          onRetry={() => projects.refetch()}
        />
      ) : null}

      {projects.data?.data.length === 0 ? (
        <EmptyState
          title="No projects yet"
          description="Create a project to register webhook endpoints and start ingesting events."
          action={
            <Button size="sm" onClick={() => setOpen(true)}>
              <Plus /> Create a project
            </Button>
          }
        />
      ) : null}

      {projects.data && projects.data.data.length > 0 ? (
        <div className="grid gap-3 sm:grid-cols-2">
          {projects.data.data.map((project: Project) => (
            <Link
              key={project.id}
              href={`/projects/${project.id}/endpoints`}
              className="group rounded-lg border border-border bg-card p-4 transition-colors hover:border-primary/40 hover:bg-muted/30"
            >
              <div className="flex items-start justify-between gap-3">
                <div className="flex items-center gap-2.5">
                  <span className="grid size-8 place-items-center rounded-md border border-border bg-background text-primary">
                    <FolderKanban className="size-4" />
                  </span>
                  <div>
                    <p className="font-medium">{project.name}</p>
                    <p className="font-mono text-[11px] text-muted-foreground">
                      {shortId(project.id)}
                    </p>
                  </div>
                </div>
                <ArrowRight className="size-4 text-muted-foreground transition-transform group-hover:translate-x-0.5 group-hover:text-foreground" />
              </div>
              <div className="mt-5 flex items-center justify-between gap-2">
                <span className="text-xs text-muted-foreground">
                  Updated {formatDate(project.updated_at)}
                </span>
                <CopyButton value={project.id} label="ID" />
              </div>
            </Link>
          ))}
        </div>
      ) : null}

      <Modal
        open={open}
        onClose={() => setOpen(false)}
        title="New project"
        description="Projects isolate endpoints, events, and delivery history."
      >
        <form
          className="space-y-4"
          onSubmit={(event) => {
            event.preventDefault()
            if (name.trim()) create.mutate()
          }}
        >
          <Field label="Project name">
            <input
              autoFocus
              className={inputClass}
              placeholder="Acme production"
              value={name}
              onChange={(event) => setName(event.target.value)}
            />
          </Field>
          {createError ? <p className="text-sm text-danger">{createError}</p> : null}
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" size="sm" onClick={() => setOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" size="sm" disabled={!name.trim() || create.isPending}>
              {create.isPending ? "Creating..." : "Create project"}
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  )
}
