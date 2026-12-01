"use client"

import type { CreatedAPIKey } from "@cove/api-client"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { KeyRound, Plus, Trash2 } from "lucide-react"
import { useParams } from "next/navigation"
import { useState } from "react"
import { Button } from "@cove/ui"
import { CopyButton } from "@/components/copy-button"
import { Field, inputClass } from "@/components/form"
import { Modal } from "@/components/modal"
import { PageHeader } from "@/components/page-header"
import { EmptyState, ErrorState, LoadingRows } from "@/components/states"
import { Table, TableShell, Td, Th, Tr } from "@/components/table"
import { useProjectClient } from "@/lib/api"
import { formatDate, shortId } from "@/lib/format"

export default function APIKeysPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const client = useProjectClient(projectId)
  const queryClient = useQueryClient()

  const [createOpen, setCreateOpen] = useState(false)
  const [name, setName] = useState("")
  const [created, setCreated] = useState<CreatedAPIKey | null>(null)
  const [revoking, setRevoking] = useState<{ id: string; name: string } | null>(null)

  const keys = useQuery({
    queryKey: ["api-keys", projectId],
    queryFn: () => client.apiKeys.list(),
    refetchInterval: 15000,
    refetchIntervalInBackground: false,
  })

  const invalidate = () => queryClient.invalidateQueries({ queryKey: ["api-keys", projectId] })

  const create = useMutation({
    mutationFn: () => client.apiKeys.create(name.trim()),
    onSuccess: (key) => {
      setCreateOpen(false)
      setName("")
      setCreated(key)
      invalidate()
    },
  })

  const revoke = useMutation({
    mutationFn: (id: string) => client.apiKeys.remove(id),
    onSuccess: () => {
      setRevoking(null)
      invalidate()
    },
  })

  return (
    <>
      <PageHeader
        eyebrow="Ingestion"
        title="API keys"
        description="Project keys authenticate event ingestion. The full key is shown once at creation."
        actions={
          <Button size="sm" onClick={() => setCreateOpen(true)}>
            <Plus /> New key
          </Button>
        }
      />

      {keys.isLoading ? <LoadingRows rows={4} /> : null}
      {keys.error ? (
        <ErrorState message="Failed to load API keys" onRetry={() => keys.refetch()} />
      ) : null}

      {keys.data && keys.data.data.length === 0 ? (
        <EmptyState
          title="No API keys"
          description="Create a key to start publishing events into this project."
          action={
            <Button size="sm" onClick={() => setCreateOpen(true)}>
              <Plus /> Create key
            </Button>
          }
        />
      ) : null}

      {keys.data && keys.data.data.length > 0 ? (
        <TableShell>
          <Table>
            <thead>
              <tr>
                <Th>Name</Th>
                <Th>Prefix</Th>
                <Th>Status</Th>
                <Th>Created</Th>
                <Th className="text-right">Actions</Th>
              </tr>
            </thead>
            <tbody>
              {keys.data.data.map((key) => (
                <Tr key={key.id}>
                  <Td>
                    <span className="inline-flex items-center gap-2">
                      <KeyRound className="size-3.5 text-muted-foreground" />
                      {key.name}
                    </span>
                  </Td>
                  <Td className="font-mono text-xs">{key.key_prefix}…</Td>
                  <Td className="text-xs">
                    {key.revoked_at ? (
                      <span className="text-danger">revoked</span>
                    ) : (
                      <span className="text-success">active</span>
                    )}
                  </Td>
                  <Td className="font-mono text-xs text-muted-foreground">
                    {formatDate(key.created_at)}
                  </Td>
                  <Td>
                    <div className="flex justify-end">
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        title="Revoke key"
                        className="text-danger hover:text-danger"
                        disabled={Boolean(key.revoked_at)}
                        onClick={() => setRevoking({ id: key.id, name: key.name })}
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
      ) : null}

      <Modal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        title="New API key"
        description="Name the key after the system that will publish events."
      >
        <form
          className="space-y-4"
          onSubmit={(event) => {
            event.preventDefault()
            if (name.trim()) create.mutate()
          }}
        >
          <Field label="Key name">
            <input
              autoFocus
              className={inputClass}
              placeholder="Production ingest"
              value={name}
              onChange={(event) => setName(event.target.value)}
            />
          </Field>
          {create.error ? (
            <p className="text-sm text-danger">
              {create.error instanceof Error ? create.error.message : "Failed to create key"}
            </p>
          ) : null}
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" size="sm" onClick={() => setCreateOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" size="sm" disabled={!name.trim() || create.isPending}>
              {create.isPending ? "Creating..." : "Create key"}
            </Button>
          </div>
        </form>
      </Modal>

      <Modal
        open={Boolean(created)}
        onClose={() => setCreated(null)}
        title="API key created"
        description="Copy this key now. It cannot be shown again."
      >
        <div className="space-y-4">
          <div className="rounded-md border border-warning/30 bg-warning/10 p-3 text-xs text-warning">
            Store this key in your secret manager. Anyone with it can publish events into this
            project.
          </div>
          <div className="flex items-center gap-2 rounded-md border border-border bg-background p-2.5">
            <code className="min-w-0 flex-1 truncate font-mono text-[13px]">{created?.key}</code>
            <CopyButton value={created?.key ?? ""} />
          </div>
          <p className="text-xs text-muted-foreground">
            Key ID {shortId(created?.id)} · prefix {created?.key_prefix}
          </p>
          <div className="flex justify-end">
            <Button size="sm" onClick={() => setCreated(null)}>
              Done
            </Button>
          </div>
        </div>
      </Modal>

      <Modal
        open={Boolean(revoking)}
        onClose={() => setRevoking(null)}
        title="Revoke API key"
        description={`Revoke “${revoking?.name ?? ""}”? Requests using it will start failing immediately.`}
      >
        {revoke.error ? (
          <p className="mb-3 text-sm text-danger">
            {revoke.error instanceof Error ? revoke.error.message : "Failed to revoke key"}
          </p>
        ) : null}
        <div className="flex justify-end gap-2">
          <Button variant="outline" size="sm" onClick={() => setRevoking(null)}>
            Cancel
          </Button>
          <Button
            variant="destructive"
            size="sm"
            disabled={revoke.isPending}
            onClick={() => revoking && revoke.mutate(revoking.id)}
          >
            {revoke.isPending ? "Revoking..." : "Revoke key"}
          </Button>
        </div>
      </Modal>
    </>
  )
}
