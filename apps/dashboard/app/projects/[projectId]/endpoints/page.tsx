"use client"

import type { Endpoint } from "@cove/api-client"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ListChecks, Plus, Power, RefreshCw, Trash2 } from "lucide-react"
import { useParams } from "next/navigation"
import { useState } from "react"
import { Button } from "@cove/ui"
import { CopyButton } from "@/components/copy-button"
import { Field, inputClass, Pagination } from "@/components/form"
import { Modal } from "@/components/modal"
import { PageHeader } from "@/components/page-header"
import { SecretModal } from "@/components/secret-modal"
import { EmptyState, ErrorState, LoadingRows } from "@/components/states"
import { StatusBadge } from "@/components/status-badge"
import { SubscriptionsModal } from "@/components/subscriptions-modal"
import { Table, TableShell, Td, Th, Tr } from "@/components/table"
import { useProjectClient } from "@/lib/api"
import { formatDate } from "@/lib/format"

const LIMIT = 20

export default function EndpointsPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const client = useProjectClient(projectId)
  const queryClient = useQueryClient()

  const [page, setPage] = useState(1)
  const [createOpen, setCreateOpen] = useState(false)
  const [url, setUrl] = useState("")
  const [secret, setSecret] = useState<{ secret: string; url: string } | null>(null)
  const [subscribing, setSubscribing] = useState<Endpoint | null>(null)
  const [deleting, setDeleting] = useState<Endpoint | null>(null)

  const endpoints = useQuery({
    queryKey: ["endpoints", projectId, page],
    queryFn: () => client.endpoints.list({ page, limit: LIMIT }),
  })

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ["endpoints", projectId] })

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

      {endpoints.isLoading ? <LoadingRows rows={4} /> : null}
      {endpoints.error ? (
        <ErrorState message="Failed to load endpoints" onRetry={() => endpoints.refetch()} />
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
        <>
          <TableShell>
            <Table>
              <thead>
                <tr>
                  <Th>URL</Th>
                  <Th>Status</Th>
                  <Th>Created</Th>
                  <Th className="text-right">Actions</Th>
                </tr>
              </thead>
              <tbody>
                {endpoints.data.data.map((endpoint) => (
                  <Tr key={endpoint.id}>
                    <Td>
                      <p className="max-w-[360px] truncate font-mono text-[13px]">{endpoint.url}</p>
                      <div className="mt-1 flex items-center gap-2">
                        <CopyButton value={endpoint.id} label={endpoint.id.slice(0, 8)} />
                        <CopyButton value={endpoint.url} label="URL" />
                      </div>
                    </Td>
                    <Td>
                      <StatusBadge status={endpoint.enabled ? "enabled" : "disabled"} />
                    </Td>
                    <Td className="font-mono text-xs text-muted-foreground">
                      {formatDate(endpoint.created_at)}
                    </Td>
                    <Td>
                      <div className="flex items-center justify-end gap-0.5">
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          title={endpoint.enabled ? "Disable" : "Enable"}
                          onClick={() => toggle.mutate(endpoint)}
                        >
                          <Power />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          title="Rotate secret"
                          onClick={() => rotate.mutate(endpoint)}
                        >
                          <RefreshCw />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          title="Subscriptions"
                          onClick={() => setSubscribing(endpoint)}
                        >
                          <ListChecks />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          title="Delete"
                          className="text-danger hover:text-danger"
                          onClick={() => setDeleting(endpoint)}
                        >
                          <Trash2 />
                        </Button>
                      </div>
                    </Td>
                  </Tr>
                ))}
              </tbody>
            </Table>
          </TableShell>
          <Pagination
            page={endpoints.data.page}
            limit={endpoints.data.limit}
            total={endpoints.data.total}
            totalPages={endpoints.data.totalPages}
            onChange={setPage}
          />
        </>
      ) : null}

      <Modal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        title="New endpoint"
        description="The endpoint URL must be publicly reachable. Private and loopback addresses are rejected."
      >
        <form
          className="space-y-4"
          onSubmit={(event) => {
            event.preventDefault()
            if (url.trim()) create.mutate()
          }}
        >
          <Field label="Endpoint URL">
            <input
              autoFocus
              className={inputClass}
              placeholder="https://example.com/webhooks/cove"
              value={url}
              onChange={(event) => setUrl(event.target.value)}
            />
          </Field>
          {create.error ? (
            <p className="text-sm text-danger">
              {create.error instanceof Error ? create.error.message : "Failed to create endpoint"}
            </p>
          ) : null}
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" size="sm" onClick={() => setCreateOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" size="sm" disabled={!url.trim() || create.isPending}>
              {create.isPending ? "Creating..." : "Create endpoint"}
            </Button>
          </div>
        </form>
      </Modal>

      <Modal
        open={Boolean(deleting)}
        onClose={() => setDeleting(null)}
        title="Delete endpoint"
        description="This removes the endpoint and its subscriptions. Existing delivery history is kept."
      >
        <p className="mb-4 break-all font-mono text-sm text-muted-foreground">{deleting?.url}</p>
        {remove.error ? (
          <p className="mb-3 text-sm text-danger">
            {remove.error instanceof Error ? remove.error.message : "Failed to delete endpoint"}
          </p>
        ) : null}
        <div className="flex justify-end gap-2">
          <Button variant="outline" size="sm" onClick={() => setDeleting(null)}>
            Cancel
          </Button>
          <Button
            variant="destructive"
            size="sm"
            disabled={remove.isPending}
            onClick={() => deleting && remove.mutate(deleting)}
          >
            {remove.isPending ? "Deleting..." : "Delete endpoint"}
          </Button>
        </div>
      </Modal>

      <SecretModal secret={secret} onClose={() => setSecret(null)} />
      <SubscriptionsModal
        projectId={projectId}
        endpoint={subscribing}
        onClose={() => setSubscribing(null)}
      />
    </>
  )
}
