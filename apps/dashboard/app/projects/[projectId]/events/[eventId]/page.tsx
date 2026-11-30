"use client"

import { useQuery } from "@tanstack/react-query"
import { ArrowLeft } from "lucide-react"
import Link from "next/link"
import { useParams } from "next/navigation"
import { CopyButton } from "@/components/copy-button"
import { EmptyState, ErrorState, LoadingRows } from "@/components/states"
import { StatusBadge } from "@/components/status-badge"
import { Table, TableShell, Td, Th, Tr } from "@/components/table"
import { useProjectClient } from "@/lib/api"
import { formatDate } from "@/lib/format"

export default function EventDetailPage() {
  const { projectId, eventId } = useParams<{ projectId: string; eventId: string }>()
  const client = useProjectClient(projectId)

  const event = useQuery({
    queryKey: ["event", projectId, eventId],
    queryFn: () => client.events.get(eventId),
  })

  return (
    <div>
      <Link
        href={`/projects/${projectId}/events`}
        className="mb-4 inline-flex items-center gap-1.5 font-mono text-[11px] tracking-[0.1em] text-muted-foreground uppercase hover:text-foreground"
      >
        <ArrowLeft className="size-3" /> Events
      </Link>

      {event.isLoading ? <LoadingRows rows={4} /> : null}
      {event.error ? (
        <ErrorState message="Failed to load event" onRetry={() => event.refetch()} />
      ) : null}

      {event.data ? (
        <>
          <div className="mb-6 flex flex-wrap items-start justify-between gap-3">
            <div>
              <h1 className="font-heading text-2xl tracking-tight">{event.data.type}</h1>
              <p className="mt-1 text-sm text-muted-foreground">
                Received {formatDate(event.data.created_at)}
              </p>
            </div>
            <div className="flex items-center gap-2">
              <CopyButton value={event.data.id} label="Event ID" />
              {event.data.idempotency_key ? (
                <CopyButton value={event.data.idempotency_key} label="Idempotency key" />
              ) : null}
            </div>
          </div>

          <section className="mb-6">
            <h2 className="mb-2 font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
              Payload
            </h2>
            <pre className="scrollbar-thin overflow-x-auto rounded-lg border border-border bg-card p-4 font-mono text-[12px] leading-relaxed">
              {JSON.stringify(event.data.payload, null, 2)}
            </pre>
          </section>

          <section>
            <h2 className="mb-2 font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
              Deliveries
            </h2>
            {event.data.deliveries.length === 0 ? (
              <EmptyState
                title="No deliveries"
                description="No endpoint in this project was subscribed to this event type."
              />
            ) : (
              <TableShell>
                <Table>
                  <thead>
                    <tr>
                      <Th>Delivery</Th>
                      <Th>Endpoint</Th>
                      <Th>Status</Th>
                      <Th>Created</Th>
                    </tr>
                  </thead>
                  <tbody>
                    {event.data.deliveries.map((delivery) => (
                      <Tr key={delivery.id}>
                        <Td>
                          <Link
                            href={`/projects/${projectId}/deliveries/${delivery.id}`}
                            className="font-mono text-[13px] text-primary hover:underline"
                          >
                            {delivery.id.slice(0, 8)}
                          </Link>
                        </Td>
                        <Td className="font-mono text-xs text-muted-foreground">
                          {delivery.endpoint_id.slice(0, 8)}
                        </Td>
                        <Td>
                          <StatusBadge status={delivery.status} />
                        </Td>
                        <Td className="font-mono text-xs text-muted-foreground">
                          {formatDate(delivery.created_at)}
                        </Td>
                      </Tr>
                    ))}
                  </tbody>
                </Table>
              </TableShell>
            )}
          </section>
        </>
      ) : null}
    </div>
  )
}
