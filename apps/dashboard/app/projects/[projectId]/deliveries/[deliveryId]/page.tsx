"use client"

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ArrowLeft, RotateCcw } from "lucide-react"
import Link from "next/link"
import { useParams } from "next/navigation"
import { useState } from "react"
import { Button } from "@cove/ui"
import { CopyButton } from "@/components/copy-button"
import { Modal } from "@/components/modal"
import { EmptyState, ErrorState, LoadingRows } from "@/components/states"
import { StatusBadge } from "@/components/status-badge"
import { Table, TableShell, Td, Th, Tr } from "@/components/table"
import { useProjectClient } from "@/lib/api"
import { formatDate } from "@/lib/format"

function Meta({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="border-b border-border/70 py-2 last:border-0">
      <p className="font-mono text-[10px] tracking-[0.12em] text-muted-foreground uppercase">
        {label}
      </p>
      <div className="mt-0.5 text-sm">{value}</div>
    </div>
  )
}

export default function DeliveryDetailPage() {
  const { projectId, deliveryId } = useParams<{ projectId: string; deliveryId: string }>()
  const client = useProjectClient(projectId)
  const queryClient = useQueryClient()
  const [confirmReplay, setConfirmReplay] = useState(false)

  const delivery = useQuery({
    queryKey: ["delivery", projectId, deliveryId],
    queryFn: () => client.deliveries.get(deliveryId),
  })

  const attempts = useQuery({
    queryKey: ["attempts", projectId, deliveryId],
    queryFn: () => client.deliveries.attempts(deliveryId),
  })

  const replay = useMutation({
    mutationFn: () => client.deliveries.replay(deliveryId),
    onSuccess: () => {
      setConfirmReplay(false)
      queryClient.invalidateQueries({ queryKey: ["delivery", projectId, deliveryId] })
      queryClient.invalidateQueries({ queryKey: ["attempts", projectId, deliveryId] })
      queryClient.invalidateQueries({ queryKey: ["deliveries", projectId] })
    },
  })

  return (
    <div>
      <Link
        href={`/projects/${projectId}/deliveries`}
        className="mb-4 inline-flex items-center gap-1.5 font-mono text-[11px] tracking-[0.1em] text-muted-foreground uppercase hover:text-foreground"
      >
        <ArrowLeft className="size-3" /> Deliveries
      </Link>

      {delivery.isLoading ? <LoadingRows rows={4} /> : null}
      {delivery.error ? (
        <ErrorState message="Failed to load delivery" onRetry={() => delivery.refetch()} />
      ) : null}

      {delivery.data ? (
        <>
          <div className="mb-6 flex flex-wrap items-start justify-between gap-3">
            <div>
              <div className="flex items-center gap-3">
                <h1 className="font-heading text-2xl tracking-tight">
                  Delivery {delivery.data.id.slice(0, 8)}
                </h1>
                <StatusBadge status={delivery.data.status} />
              </div>
              <p className="mt-1 text-sm text-muted-foreground">
                Created {formatDate(delivery.data.created_at)}
              </p>
            </div>
            <div className="flex items-center gap-2">
              <CopyButton value={delivery.data.id} label="Delivery ID" />
              <Button size="sm" variant="outline" onClick={() => setConfirmReplay(true)}>
                <RotateCcw /> Replay
              </Button>
            </div>
          </div>

          <div className="mb-6 grid gap-x-8 rounded-lg border border-border bg-card px-4 py-2 md:grid-cols-2">
            <Meta
              label="Event"
              value={
                <Link
                  href={`/projects/${projectId}/events/${delivery.data.event_id}`}
                  className="font-mono text-sm text-primary hover:underline"
                >
                  {delivery.data.event_id}
                </Link>
              }
            />
            <Meta
              label="Endpoint"
              value={<span className="font-mono text-sm">{delivery.data.endpoint_id}</span>}
            />
            <Meta label="Attempts" value={<span className="font-mono">{delivery.data.attempts}</span>} />
            <Meta
              label="Next attempt"
              value={<span className="font-mono text-sm">{formatDate(delivery.data.next_attempt_at)}</span>}
            />
            <Meta
              label="Last response"
              value={<span className="font-mono">{delivery.data.last_response_code ?? "—"}</span>}
            />
            <Meta
              label="Delivered at"
              value={<span className="font-mono text-sm">{formatDate(delivery.data.delivered_at)}</span>}
            />
            <Meta
              label="Last error"
              value={
                <span className="font-mono text-sm text-danger">{delivery.data.last_error ?? "—"}</span>
              }
            />
            <Meta
              label="Replay of"
              value={
                delivery.data.replay_of_delivery_id ? (
                  <Link
                    href={`/projects/${projectId}/deliveries/${delivery.data.replay_of_delivery_id}`}
                    className="font-mono text-sm text-primary hover:underline"
                  >
                    {delivery.data.replay_of_delivery_id.slice(0, 8)}
                  </Link>
                ) : (
                  <span className="text-muted-foreground">—</span>
                )
              }
            />
          </div>

          <section>
            <h2 className="mb-2 font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
              Attempts
            </h2>
            {attempts.isLoading ? <LoadingRows rows={2} /> : null}
            {attempts.data && attempts.data.data.length === 0 ? (
              <EmptyState
                title="No attempts recorded"
                description="The worker has not tried this delivery yet, or it was created by a replay."
              />
            ) : null}
            {attempts.data && attempts.data.data.length > 0 ? (
              <TableShell>
                <Table>
                  <thead>
                    <tr>
                      <Th>#</Th>
                      <Th>Status</Th>
                      <Th>Duration</Th>
                      <Th>Attempted</Th>
                      <Th>Error</Th>
                    </tr>
                  </thead>
                  <tbody>
                    {attempts.data.data.map((attempt) => (
                      <Tr key={attempt.id}>
                        <Td className="font-mono text-xs">{attempt.attempt_number}</Td>
                        <Td className="font-mono text-xs">
                          {attempt.response_status ?? "—"}
                          {attempt.is_replay ? (
                            <span className="ml-2 text-[10px] text-muted-foreground">replay</span>
                          ) : null}
                        </Td>
                        <Td className="font-mono text-xs">{attempt.duration_ms} ms</Td>
                        <Td className="font-mono text-xs text-muted-foreground">
                          {formatDate(attempt.attempted_at)}
                        </Td>
                        <Td className="max-w-[280px] truncate font-mono text-xs text-danger">
                          {attempt.error ?? "—"}
                        </Td>
                      </Tr>
                    ))}
                  </tbody>
                </Table>
              </TableShell>
            ) : null}
          </section>
        </>
      ) : null}

      <Modal
        open={confirmReplay}
        onClose={() => setConfirmReplay(false)}
        title="Replay delivery"
        description="This queues a new delivery for the same event and endpoint. The original history is preserved."
      >
        {replay.error ? (
          <p className="mb-3 text-sm text-danger">
            {replay.error instanceof Error ? replay.error.message : "Replay failed"}
          </p>
        ) : null}
        <div className="flex justify-end gap-2">
          <Button variant="outline" size="sm" onClick={() => setConfirmReplay(false)}>
            Cancel
          </Button>
          <Button size="sm" disabled={replay.isPending} onClick={() => replay.mutate()}>
            {replay.isPending ? "Scheduling..." : "Replay now"}
          </Button>
        </div>
      </Modal>
    </div>
  )
}
