"use client"

import type { Endpoint } from "@cove/api-client"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  MoreHorizontal,
  Plus,
} from "lucide-react"
import { useParams } from "next/navigation"
import { useState } from "react"
import { Button, DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger, Toggle } from "@cove/ui"
import { CopyButton } from "@/components/copy-button"
import { Field, inputClass } from "@/components/form"
import { Modal } from "@/components/modal"
import { PageHeader } from "@/components/page-header"
import { SecretModal } from "@/components/secret-modal"
import { EmptyState, ErrorState, LoadingRows } from "@/components/states"
import { StatusBadge } from "@/components/status-badge"
import { SubscriptionsModal } from "@/components/subscriptions-modal"
import { Table, TableShell, Td, Th, Tr } from "@/components/table"
import { useProjectClient } from "@/lib/api"
import { errorMessage, formatMs, formatRate } from "@/lib/format"

export default function EndpointsPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const client = useProjectClient(projectId)
  const queryClient = useQueryClient()

  const [createOpen, setCreateOpen] = useState(false)
  const [url, setUrl] = useState("")
  const [secret, setSecret] = useState<{ secret: string; url: string } | null>(null)
  const [subscribing, setSubscribing] = useState<Endpoint | null>(null)
  const [deleting, setDeleting] = useState<Endpoint | null>(null)
  const [editing, setEditing] = useState<Endpoint | null>(null)
  const [editUrl, setEditUrl] = useState("")
  const [sortSlowest, setSortSlowest] = useState(true)

  const endpoints = useQuery({
    queryKey: ["endpoints", projectId],
    queryFn: () => client.endpoints.list({ page: 1, limit: 100 }),
    refetchInterval: 15000,
    refetchIntervalInBackground: false,
  })

  const overview = useQuery({
    queryKey: ["overview", projectId],
    queryFn: () => client.overview.get({}),
    refetchInterval: 15000,
    refetchIntervalInBackground: false,
  })

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ["endpoints", projectId] })
    queryClient.invalidateQueries({ queryKey: ["overview", projectId] })
  }

  const create = useMutation({
    mutationFn: () => client.endpoints.create({ url: url.trim(), enabled: true }),
    onSuccess: (created) => {
      setCreateOpen(false)
      setUrl("")
      setSecret({ secret: created.secret, url: created.url })
      invalidate()
    },
  })

  const toggle = useMutation({
    mutationFn: (endpoint: Endpoint) =>
      client.endpoints.update(endpoint.id, { enabled: !endpoint.enabled }),
    onSuccess: invalidate,
  })

  const rotate = useMutation({
    mutationFn: (endpoint: Endpoint) => client.endpoints.rotateSecret(endpoint.id),
    onSuccess: (rotated) => {
      setSecret({ secret: rotated.secret, url: rotated.url })
      invalidate()
    },
  })

  const remove = useMutation({
    mutationFn: (endpoint: Endpoint) => client.endpoints.remove(endpoint.id),
    onSuccess: () => {
      setDeleting(null)
      invalidate()
    },
  })

  const updateUrl = useMutation({
    mutationFn: () => client.endpoints.update(editing!.id, { url: editUrl.trim() }),
    onSuccess: () => {
      setEditing(null)
      setEditUrl("")
      invalidate()
    },
  })

  const statFor = (id: string) => overview.data?.endpoints.find((e) => e.endpoint_id === id)

  const rows = [...(endpoints.data?.data ?? [])].sort((a, b) => {
    if (!sortSlowest) return 0
    const pa = statFor(a.id)?.p95_duration_ms ?? 0
    const pb = statFor(b.id)?.p95_duration_ms ?? 0
    return pb - pa
  })

  return (
    <>
      <PageHeader
        eyebrow="Destinations"
        title="Endpoints"
        description="Webhook receivers owned by this project. Each endpoint has its own signing secret and event subscriptions."
        actions={
          <Button size="sm" onClick={() => setCreateOpen(true)}>
            <Plus /> New endpoint
          </Button>
        }
      />

      <div className="mb-4 flex items-center gap-2">
        <button
          type="button"
          onClick={() => setSortSlowest((v) => !v)}
          className="inline-flex items-center gap-1.5 rounded-md border border-border bg-card px-2.5 py-1.5 text-xs font-medium hover:bg-muted"
        >
          {sortSlowest ? "Slowest first" : "Default order"}
        </button>
      </div>

      {endpoints.isLoading ? <LoadingRows rows={4} /> : null}
      {endpoints.error ? (
        <ErrorState message={errorMessage(endpoints.error)} onRetry={() => endpoints.refetch()} />
      ) : null}

      {endpoints.data && endpoints.data.data.length === 0 ? (
        <EmptyState
          title="No endpoints"
          description="Register a URL to start receiving signed webhook deliveries."
          action={
            <Button size="sm" onClick={() => setCreateOpen(true)}>
              <Plus /> Add endpoint
            </Button>
          }
        />
      ) : null}

      {endpoints.data && endpoints.data.data.length > 0 ? (
        <TableShell>
          <Table>
            <thead>
              <tr>
                <Th>URL</Th>
                <Th>Status</Th>
                <Th>Success</Th>
                <Th>p95</Th>
                <Th>Deliveries</Th>
                <Th className="text-right">Actions</Th>
              </tr>
            </thead>
            <tbody>
              {rows.map((endpoint) => {
                const stat = statFor(endpoint.id)
                return (
                  <Tr key={endpoint.id}>
                    <Td>
                      <p className="max-w-[360px] truncate font-mono text-[13px]">{endpoint.url}</p>
                      <div className="mt-1 flex items-center gap-2">
                        <CopyButton value={endpoint.id} label={endpoint.id.slice(0, 8)} />
                      </div>
                    </Td>
                    <Td>
                      <div className="flex items-center gap-2">
                        <StatusBadge status={endpoint.enabled ? "enabled" : "disabled"} />
                        <Toggle
                          checked={endpoint.enabled}
                          onCheckedChange={() => toggle.mutate(endpoint)}
                          label="Enabled"
                        />
                      </div>
                    </Td>
                    <Td className="font-mono text-xs text-muted-foreground">
                      {stat ? formatRate(stat.success_rate) : "—"}
                    </Td>
                    <Td className="font-mono text-xs text-muted-foreground">
                      {stat ? formatMs(stat.p95_duration_ms) : "—"}
                    </Td>
                    <Td className="font-mono text-xs text-muted-foreground">
                      {stat ? stat.deliveries : "—"}
                    </Td>
                    <Td>
                      <div className="flex items-center justify-end">
                        <DropdownMenu>
                          <DropdownMenuTrigger className="inline-flex size-8 items-center justify-center rounded-md hover:bg-muted">
                            <MoreHorizontal className="size-4" />
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
                            <DropdownMenuItem onClick={() => { setEditing(endpoint); setEditUrl(endpoint.url) }}>
                              Edit URL
                            </DropdownMenuItem>
                            <DropdownMenuItem onClick={() => setSubscribing(endpoint)}>
                              Subscriptions
                            </DropdownMenuItem>
                            <DropdownMenuItem onClick={() => toggle.mutate(endpoint)}>
                              {endpoint.enabled ? "Disable" : "Enable"}
                            </DropdownMenuItem>
                            <DropdownMenuItem onClick={() => rotate.mutate(endpoint)}>
                              Rotate secret
                            </DropdownMenuItem>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem
                              className="text-danger"
                              onClick={() => setDeleting(endpoint)}
                            >
                              Delete
                            </DropdownMenuItem>
                          </DropdownMenuContent>
                        </DropdownMenu>
                      </div>
                    </Td>
                  </Tr>
                )
              })}
            </tbody>
          </Table>
        </TableShell>
      ) : null}

      <Modal open={createOpen} onClose={() => setCreateOpen(false)} title="New endpoint" description="The endpoint URL must be publicly reachable. Private and loopback addresses are rejected.">
        <form className="space-y-4" onSubmit={(event) => { event.preventDefault(); if (url.trim()) create.mutate() }}>
          <Field label="Endpoint URL">
            <input autoFocus className={inputClass} placeholder="https://example.com/webhooks/cove" value={url} onChange={(event) => setUrl(event.target.value)} />
          </Field>
          {create.error ? <p className="text-sm text-danger">{create.error instanceof Error ? create.error.message : "Failed to create endpoint"}</p> : null}
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" size="sm" onClick={() => setCreateOpen(false)}>Cancel</Button>
            <Button type="submit" size="sm" disabled={!url.trim() || create.isPending}>{create.isPending ? "Creating..." : "Create endpoint"}</Button>
          </div>
        </form>
      </Modal>

      <Modal open={Boolean(editing)} onClose={() => setEditing(null)} title="Edit endpoint URL" description="Changing the URL affects future deliveries only.">
        <form className="space-y-4" onSubmit={(event) => { event.preventDefault(); if (editUrl.trim()) updateUrl.mutate() }}>
          <Field label="Endpoint URL">
            <input autoFocus className={inputClass} value={editUrl} onChange={(event) => setEditUrl(event.target.value)} />
          </Field>
          {updateUrl.error ? <p className="text-sm text-danger">{updateUrl.error instanceof Error ? updateUrl.error.message : "Failed to update"}</p> : null}
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" size="sm" onClick={() => setEditing(null)}>Cancel</Button>
            <Button type="submit" size="sm" disabled={!editUrl.trim() || updateUrl.isPending}>{updateUrl.isPending ? "Saving..." : "Save"}</Button>
          </div>
        </form>
      </Modal>

      <Modal open={Boolean(deleting)} onClose={() => setDeleting(null)} title="Delete endpoint" description="This removes the endpoint and its subscriptions. Existing delivery history is kept.">
        <p className="mb-4 break-all font-mono text-sm text-muted-foreground">{deleting?.url}</p>
        {remove.error ? <p className="mb-3 text-sm text-danger">{remove.error instanceof Error ? remove.error.message : "Failed to delete endpoint"}</p> : null}
        <div className="flex justify-end gap-2">
          <Button variant="outline" size="sm" onClick={() => setDeleting(null)}>Cancel</Button>
          <Button variant="destructive" size="sm" disabled={remove.isPending} onClick={() => deleting && remove.mutate(deleting)}>
            {remove.isPending ? "Deleting..." : "Delete endpoint"}
          </Button>
        </div>
      </Modal>

      <SecretModal secret={secret} onClose={() => setSecret(null)} />
      <SubscriptionsModal projectId={projectId} endpoint={subscribing} onClose={() => setSubscribing(null)} />
    </>
  )
}
