"use client"

import type { DeliveryStatus } from "@cove/api-client"
import { useQuery } from "@tanstack/react-query"
import Link from "next/link"
import { useParams } from "next/navigation"
import { useState } from "react"
import { inputClass, Pagination } from "@/components/form"
import { PageHeader } from "@/components/page-header"
import { EmptyState, ErrorState, LoadingRows } from "@/components/states"
import { StatusBadge } from "@/components/status-badge"
import { Table, TableShell, Td, Th, Tr } from "@/components/table"
import { useProjectClient } from "@/lib/api"
import { formatDate, shortId } from "@/lib/format"

const LIMIT = 25

const statuses: Array<DeliveryStatus | ""> = [
  "",
  "pending",
  "processing",
  "delivered",
  "retry_scheduled",
  "failed",
]

export default function DeliveriesPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const client = useProjectClient(projectId)
  const [page, setPage] = useState(1)
  const [status, setStatus] = useState<DeliveryStatus | "">("")

  const deliveries = useQuery({
    queryKey: ["deliveries", projectId, page, status],
    queryFn: () =>
      client.deliveries.list({
        limit: LIMIT,
        offset: (page - 1) * LIMIT,
        status: status || undefined,
      }),
  })

  return (
    <>
      <PageHeader
        eyebrow="Delivery"
        title="Deliveries"
        description="Attempt history, retry state, and manual replay for every event and endpoint pair."
      />

      <div className="mb-4 flex max-w-xs items-center gap-2">
        <select
          className={inputClass}
          value={status}
          onChange={(event) => {
            setPage(1)
            setStatus(event.target.value as DeliveryStatus | "")
          }}
        >
          {statuses.map((value) => (
            <option key={value || "all"} value={value}>
              {value ? value.replace("_", " ") : "All statuses"}
            </option>
          ))}
        </select>
      </div>

      {deliveries.isLoading ? <LoadingRows rows={6} /> : null}
      {deliveries.error ? (
        <ErrorState message="Failed to load deliveries" onRetry={() => deliveries.refetch()} />
      ) : null}

      {deliveries.data && deliveries.data.data.length === 0 ? (
        <EmptyState
          title="No deliveries"
          description="Deliveries appear when an event matches an enabled endpoint subscription."
        />
      ) : null}

      {deliveries.data && deliveries.data.data.length > 0 ? (
        <>
          <TableShell>
            <Table>
              <thead>
                <tr>
                  <Th>Delivery</Th>
                  <Th>Event</Th>
                  <Th>Endpoint</Th>
                  <Th>Status</Th>
                  <Th>Attempts</Th>
                  <Th>Last code</Th>
                  <Th>Created</Th>
                </tr>
              </thead>
              <tbody>
                {deliveries.data.data.map((delivery) => (
                  <Tr key={delivery.id}>
                    <Td>
                      <Link
                        href={`/projects/${projectId}/deliveries/${delivery.id}`}
                        className="font-mono text-[13px] text-primary hover:underline"
                      >
                        {shortId(delivery.id)}
                      </Link>
                    </Td>
                    <Td className="font-mono text-xs text-muted-foreground">
                      {shortId(delivery.event_id)}
                    </Td>
                    <Td className="font-mono text-xs text-muted-foreground">
                      {shortId(delivery.endpoint_id)}
                    </Td>
                    <Td>
                      <StatusBadge status={delivery.status} />
                    </Td>
                    <Td className="font-mono text-xs">{delivery.attempts}</Td>
                    <Td className="font-mono text-xs text-muted-foreground">
                      {delivery.last_response_code ?? "—"}
                    </Td>
                    <Td className="font-mono text-xs text-muted-foreground">
                      {formatDate(delivery.created_at)}
                    </Td>
                  </Tr>
                ))}
              </tbody>
            </Table>
          </TableShell>
          <Pagination
            page={deliveries.data.page}
            limit={deliveries.data.limit}
            total={deliveries.data.total}
            totalPages={deliveries.data.totalPages}
            onChange={setPage}
          />
        </>
      ) : null}
    </>
  )
}
