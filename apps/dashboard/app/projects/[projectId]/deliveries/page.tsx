"use client"

import type { Delivery, DeliveryStatus, OverviewResponse } from "@cove/api-client"
import { MAX_DELIVERY_ATTEMPTS } from "@cove/api-client"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Filter, LayoutGrid, List, RotateCcw } from "lucide-react"
import Link from "next/link"
import { useParams, useRouter, useSearchParams } from "next/navigation"
import { useMemo, useState } from "react"
import { StatusBadge } from "@/components/status-badge"
import { EmptyState, ErrorState, LoadingRows } from "@/components/states"
import { PageHeader } from "@/components/page-header"
import { Panel, PanelBody, PanelHeader } from "@cove/ui"
import { SegmentedTabs } from "@cove/ui"
import { StatusDot } from "@cove/ui"
import { useProjectClient } from "@/lib/api"
import { errorMessage, formatRelative, shortId } from "@/lib/format"

const LIMIT = 100

function noteFor(d: Delivery): string {
  if (d.status === "delivered") {
    return d.attempts <= 1 ? "Delivered on the first attempt" : `Delivered after ${d.attempts} attempts`
  }
  if (d.status === "failed") {
    return d.last_error ?? (d.last_response_code ? `HTTP ${d.last_response_code}` : "Failed")
  }
  if (d.status === "retry_scheduled") {
    return d.next_attempt_at ? `Retrying ${formatRelative(d.next_attempt_at)}` : "Retrying"
  }
  if (d.status === "processing") return "Sending now"
  return "Queued"
}

function hostOf(d: Delivery): string {
  return d.endpoint_url || d.endpoint_id
}

export default function DeliveriesPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const client = useProjectClient(projectId)
  const queryClient = useQueryClient()
  const router = useRouter()
  const searchParams = useSearchParams()

  const statusParam = (searchParams.get("status") ?? "") as DeliveryStatus | ""
  const endpointParam = searchParams.get("endpoint") ?? ""
  const [status, setStatus] = useState<DeliveryStatus | "">(statusParam)
  const [endpointId, setEndpointId] = useState(endpointParam)
  const [grouped, setGrouped] = useState(true)
  const [expandedGroups, setExpandedGroups] = useState<Record<string, boolean>>({})

  const overview = useQuery({
    queryKey: ["overview", projectId],
    queryFn: () => client.overview.get({}),
    refetchInterval: 15000,
    refetchIntervalInBackground: false,
  })

  const deliveries = useQuery({
    queryKey: ["deliveries", projectId, status, endpointId],
    queryFn: () =>
      client.deliveries.list({
        limit: LIMIT,
        status: status || undefined,
        endpoint_id: endpointId || undefined,
      }),
    refetchInterval: 15000,
    refetchIntervalInBackground: false,
  })

  const replay = useMutation({
    mutationFn: (id: string) => client.deliveries.replay(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["deliveries", projectId] })
      queryClient.invalidateQueries({ queryKey: ["overview", projectId] })
    },
  })

  const counts = (overview.data as OverviewResponse | undefined)?.status_counts

  const tabs = [
    { value: "", label: "All", count: counts?.all },
    { value: "failed", label: "Needs replay", count: counts?.needs_replay },
    { value: "retry_scheduled", label: "Retrying", count: counts?.retrying },
    { value: "processing", label: "In flight", count: counts?.in_flight },
    { value: "delivered", label: "Delivered", count: counts?.delivered },
  ]

  const groupedRows = useMemo(() => {
    const rows = deliveries.data?.data ?? []
    const map = new Map<string, Delivery[]>()
    for (const d of rows) {
      const key = hostOf(d)
      if (!map.has(key)) map.set(key, [])
      map.get(key)!.push(d)
    }
    return Array.from(map.entries())
  }, [deliveries.data])

  const groups: Array<[string, Delivery[]]> = grouped
    ? groupedRows
    : [["All", deliveries.data?.data ?? []]]

  const updateParam = (key: string, value: string) => {
    const params = new URLSearchParams(window.location.search)
    if (value) params.set(key, value)
    else params.delete(key)
    router.replace(`/projects/${projectId}/deliveries?${params.toString()}`)
  }

  return (
    <>
      <PageHeader
        eyebrow="Delivery"
        title="Deliveries"
        description="Attempt history, retry state, and manual replay for every event and endpoint pair."
      />

      <div className="mb-4 flex flex-wrap items-center gap-2">
        <SegmentedTabs
          ariaLabel="Status"
          items={tabs}
          value={status}
          onValueChange={(v) => {
            setStatus(v as DeliveryStatus | "")
            updateParam("status", v)
          }}
        />
      </div>

      <div className="mb-4 flex flex-wrap items-center gap-2">
        <div className="inline-flex items-center gap-1.5 rounded-md border border-border bg-card px-2.5 py-1.5 text-xs">
          <Filter className="size-3.5 text-muted-foreground" />
          <select
            value={endpointId}
            onChange={(e) => {
              setEndpointId(e.target.value)
              updateParam("endpoint", e.target.value)
            }}
            className="bg-transparent text-xs outline-none"
          >
            <option value="">All endpoints</option>
            {overview.data?.endpoints.map((ep) => (
              <option key={ep.endpoint_id} value={ep.endpoint_id}>
                {ep.url}
              </option>
            ))}
          </select>
        </div>
        <button
          type="button"
          onClick={() => setGrouped((g) => !g)}
          className="inline-flex items-center gap-1.5 rounded-md border border-border bg-card px-2.5 py-1.5 text-xs font-medium hover:bg-muted"
        >
          {grouped ? <LayoutGrid className="size-3.5" /> : <List className="size-3.5" />}
          {grouped ? "Grouped" : "Flat"}
        </button>
        <span className="font-mono text-[11px] text-muted-foreground">
          {deliveries.data?.total ?? 0} total · max {MAX_DELIVERY_ATTEMPTS} attempts
        </span>
      </div>

      {deliveries.isLoading ? <LoadingRows rows={6} /> : null}
      {deliveries.error ? (
        <ErrorState message={errorMessage(deliveries.error)} onRetry={() => deliveries.refetch()} />
      ) : null}

      {deliveries.data && deliveries.data.data.length === 0 ? (
        <EmptyState
          title="No deliveries"
          description="Deliveries appear when an event matches an enabled endpoint subscription."
        />
      ) : null}

      {deliveries.data && deliveries.data.data.length > 0 ? (
        <div className="flex flex-col gap-3">
          {groups.map(([host, rows]) => {
            const isExpanded = expandedGroups[host] ?? false
            const visible = isExpanded ? rows : rows.slice(0, 8)
            const hidden = rows.length - visible.length
            return (
              <Panel key={host}>
                <PanelHeader>
                  <span className="truncate font-mono text-[12px]">{host}</span>
                  <span className="ml-auto font-mono text-[11px] text-muted-foreground">
                    {rows.length} in this page
                  </span>
                </PanelHeader>
                <PanelBody className="flex flex-col gap-1.5">
                  {visible.map((d) => (
                    <div
                      key={d.id}
                      className="flex flex-wrap items-center gap-3 rounded-md border border-border bg-card/40 px-3 py-2"
                    >
                      <StatusDot status={d.status} />
                      <Link
                        href={`/projects/${projectId}/deliveries/${d.id}`}
                        className="font-mono text-[12px] text-primary hover:underline"
                      >
                        {shortId(d.id)}
                      </Link>
                      <span className="font-mono text-[11px] text-muted-foreground">{d.event_type}</span>
                      <span className="min-w-0 flex-1 truncate text-[12px] text-muted-foreground">
                        {noteFor(d)}
                      </span>
                      <span className="font-mono text-[11px] tabular-nums text-muted-foreground">
                        {d.attempts}/{MAX_DELIVERY_ATTEMPTS}
                      </span>
                      <StatusBadge status={d.status} />
                      {d.status === "failed" ? (
                        <button
                          type="button"
                          disabled={replay.isPending}
                          onClick={() => replay.mutate(d.id)}
                          className="inline-flex items-center gap-1 rounded-md border border-border px-2 py-1 text-xs font-medium hover:bg-muted disabled:opacity-50"
                        >
                          <RotateCcw className="size-3" />
                          Replay
                        </button>
                      ) : null}
                    </div>
                  ))}
                  {hidden > 0 ? (
                    <button
                      type="button"
                      onClick={() =>
                        setExpandedGroups((prev) => ({ ...prev, [host]: true }))
                      }
                      className="self-start text-xs text-primary hover:underline"
                    >
                      Show {hidden} more
                    </button>
                  ) : null}
                </PanelBody>
              </Panel>
            )
          })}
        </div>
      ) : null}
    </>
  )
}
