"use client"

import { useQuery } from "@tanstack/react-query"
import { Search } from "lucide-react"
import Link from "next/link"
import { useParams } from "next/navigation"
import { useState } from "react"
import { Button } from "@cove/ui"
import { inputClass, Pagination } from "@/components/form"
import { PageHeader } from "@/components/page-header"
import { EmptyState, ErrorState, LoadingRows } from "@/components/states"
import { Table, TableShell, Td, Th, Tr } from "@/components/table"
import { useProjectClient } from "@/lib/api"
import { formatDate, shortId } from "@/lib/format"

const LIMIT = 25

export default function EventsPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const client = useProjectClient(projectId)
  const [page, setPage] = useState(1)
  const [typeInput, setTypeInput] = useState("")
  const [type, setType] = useState("")

  const events = useQuery({
    queryKey: ["events", projectId, page, type],
    queryFn: () => client.events.list({ page, limit: LIMIT, type: type || undefined }),
    refetchInterval: 15000,
    refetchIntervalInBackground: false,
  })

  return (
    <>
      <PageHeader
        eyebrow="Ingestion"
        title="Events"
        description="Every accepted event, the deliveries it created, and the payload that was fanned out."
      />

      <form
        className="mb-4 flex max-w-md items-center gap-2"
        onSubmit={(event) => {
          event.preventDefault()
          setPage(1)
          setType(typeInput.trim())
        }}
      >
        <div className="relative flex-1">
          <Search className="absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground" />
          <input
            className={`${inputClass} pl-8 font-mono text-[13px]`}
            placeholder="Filter by event type"
            value={typeInput}
            onChange={(event) => setTypeInput(event.target.value)}
          />
        </div>
        <Button type="submit" variant="outline" size="sm">
          Filter
        </Button>
        {type ? (
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => {
              setType("")
              setTypeInput("")
              setPage(1)
            }}
          >
            Clear
          </Button>
        ) : null}
      </form>

      {events.isLoading ? <LoadingRows rows={6} /> : null}
      {events.error ? (
        <ErrorState message="Failed to load events" onRetry={() => events.refetch()} />
      ) : null}

      {events.data && events.data.data.length === 0 ? (
        <EmptyState
          title={type ? "No events match this filter" : "No events yet"}
          description={
            type
              ? "Try a different event type."
              : "Publish an event with a project API key to see it here."
          }
        />
      ) : null}

      {events.data && events.data.data.length > 0 ? (
        <>
          <TableShell>
            <Table>
              <thead>
                <tr>
                  <Th>Type</Th>
                  <Th>Event</Th>
                  <Th>Idempotency key</Th>
                  <Th>Received</Th>
                </tr>
              </thead>
              <tbody>
                {events.data.data.map((event) => (
                  <Tr key={event.id}>
                    <Td>
                      <Link
                        href={`/projects/${projectId}/events/${event.id}`}
                        className="font-mono text-[13px] text-primary hover:underline"
                      >
                        {event.type}
                      </Link>
                    </Td>
                    <Td className="font-mono text-xs text-muted-foreground">{shortId(event.id)}</Td>
                    <Td className="font-mono text-xs text-muted-foreground">
                      {event.idempotency_key || "—"}
                    </Td>
                    <Td className="font-mono text-xs text-muted-foreground">
                      {formatDate(event.created_at)}
                    </Td>
                  </Tr>
                ))}
              </tbody>
            </Table>
          </TableShell>
          <Pagination
            page={events.data.page}
            limit={events.data.limit}
            total={events.data.total}
            totalPages={events.data.totalPages}
            onChange={setPage}
          />
        </>
      ) : null}
    </>
  )
}
