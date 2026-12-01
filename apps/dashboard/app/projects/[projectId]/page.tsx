"use client"

""
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Download, RotateCcw } from "lucide-react"
import Link from "next/link"
import { useParams, useRouter, useSearchParams } from "next/navigation"
import { useCallback, useMemo, useState } from "react"
import {
  CartesianGrid,
  Legend,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts"
import { EmptyState, ErrorState, LoadingRows } from "@/components/states"
import { PageHeader } from "@/components/page-header"
import { Panel, PanelBody, PanelHeader } from "@cove/ui"
import { SegmentedTabs } from "@cove/ui"
import { Stat } from "@cove/ui"
import { StatusBadge } from "@/components/status-badge"
import { useProjectClient } from "@/lib/api"
import { errorMessage } from "@/lib/format"

const RANGE_OPTIONS = [
  { value: "7", label: "7d" },
  { value: "14", label: "14d" },
  { value: "30", label: "30d" },
  { value: "custom", label: "Custom" },
]

function defaultRange(days: number) {
  const to = new Date()
  to.setUTCSeconds(0, 0)
  const from = new Date(to.getTime() - days * 24 * 60 * 60 * 1000)
  return { from: from.toISOString(), to: to.toISOString() }
}

function pctChange(current: number | null, previous: number | null): { value: string; tone: "up" | "down" | "flat" } | undefined {
  if (current === null || previous === null || previous === 0) return undefined
  const delta = ((current - previous) / Math.abs(previous)) * 100
  const sign = delta > 0 ? "+" : ""
  const tone: "up" | "down" | "flat" = Math.abs(delta) < 0.05 ? "flat" : delta > 0 ? "up" : "down"
  return { value: `${sign}${delta.toFixed(1)}%`, tone }
}

function ppChange(current: number | null, previous: number | null): { value: string; tone: "up" | "down" | "flat" } | undefined {
  if (current === null || previous === null) return undefined
  const delta = (current - previous) * 100
  const sign = delta > 0 ? "+" : ""
  const tone: "up" | "down" | "flat" = Math.abs(delta) < 0.05 ? "flat" : delta > 0 ? "up" : "down"
  return { value: `${sign}${delta.toFixed(1)}pp`, tone }
}

function formatNumber(value: number) {
  return new Intl.NumberFormat("en-US").format(value)
}

function formatMs(value: number | null) {
  if (value === null) return "—"
  return `${Math.round(value)}ms`
}

function formatRate(value: number | null) {
  if (value === null) return "—"
  return `${(value * 100).toFixed(1)}%`
}

export default function OverviewPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const client = useProjectClient(projectId)
  const queryClient = useQueryClient()
  const router = useRouter()
  const searchParams = useSearchParams()

  const rangeParam = searchParams.get("range") ?? "7"
  const fromParam = searchParams.get("from")
  const toParam = searchParams.get("to")

  const [range, setRange] = useState(rangeParam)
  const [customFrom, setCustomFrom] = useState(fromParam ?? "")
  const [customTo, setCustomTo] = useState(toParam ?? "")
  const [showCustom, setShowCustom] = useState(rangeParam === "custom")

  const computed = useMemo(() => {
    if (range === "custom") {
      if (!customFrom || !customTo) return null
      return { from: new Date(customFrom).toISOString(), to: new Date(customTo).toISOString() }
    }
    const days = Number(range)
    return defaultRange(Number.isFinite(days) ? days : 7)
  }, [range, customFrom, customTo])

  const overview = useQuery({
    queryKey: ["overview", projectId, computed?.from, computed?.to],
    queryFn: () =>
      client.overview.get({
        from: computed!.from,
        to: computed!.to,
      }),
    enabled: !!computed,
    refetchInterval: 15000,
    refetchIntervalInBackground: false,
  })

  const replay = useMutation({
    mutationFn: (id: string) => client.deliveries.replay(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["overview", projectId] })
      queryClient.invalidateQueries({ queryKey: ["deliveries", projectId] })
    },
  })

  const applyRange = useCallback(
    (next: string) => {
      setRange(next)
      setShowCustom(next === "custom")
      const params = new URLSearchParams(searchParams.toString())
      params.set("range", next)
      if (next !== "custom") {
        params.delete("from")
        params.delete("to")
        router.replace(`/projects/${projectId}?${params.toString()}`)
      } else {
        router.replace(`/projects/${projectId}?${params.toString()}`)
      }
    },
    [projectId, router, searchParams],
  )

  const applyCustom = useCallback(() => {
    if (!customFrom || !customTo) return
    const params = new URLSearchParams(searchParams.toString())
    params.set("range", "custom")
    params.set("from", customFrom)
    params.set("to", customTo)
    router.replace(`/projects/${projectId}?${params.toString()}`)
  }, [customFrom, customTo, projectId, router, searchParams])

  const data = overview.data

  const dailyByDate = useMemo(() => {
    if (!data) return []
    const dates = Array.from(new Set(data.daily.map((p) => p.date))).sort()
    return dates.map((date) => {
      const row: Record<string, string | number> = { date }
      data.endpoints.forEach((ep, idx) => {
        const point = data.daily.find((p) => p.date === date && p.endpoint_id === ep.endpoint_id)
        row[`s${idx}`] = point?.count ?? 0
        row[`_url${idx}`] = ep.url
      })
      return row
    })
  }, [data])

  const exportCsv = useCallback(() => {
    if (!data) return
    const lines: string[] = []
    lines.push("metric,value")
    lines.push(`events_received,${data.totals.events_received}`)
    lines.push(`deliveries,${data.totals.deliveries}`)
    lines.push(`delivered,${data.totals.delivered}`)
    lines.push(`failed,${data.totals.failed}`)
    lines.push(`in_flight,${data.totals.in_flight}`)
    lines.push(`success_rate,${data.totals.success_rate ?? ""}`)
    lines.push(`p95_duration_ms,${data.totals.p95_duration_ms ?? ""}`)
    lines.push(`backlog,${data.totals.backlog}`)
    lines.push("")
    lines.push("date,endpoint_url,count")
    data.daily.forEach((p) => lines.push(`${p.date},${p.endpoint_url},${p.count}`))
    const blob = new Blob([lines.join("\n")], { type: "text/csv" })
    const url = URL.createObjectURL(blob)
    const a = document.createElement("a")
    a.href = url
    a.download = `cove-overview-${data.from.slice(0, 10)}.csv`
    a.click()
    URL.revokeObjectURL(url)
  }, [data])

  return (
    <>
      <PageHeader
        eyebrow="Overview"
        title="Overview"
        description="Delivery health, throughput and the items that need your attention."
        actions={
          <button
            type="button"
            onClick={exportCsv}
            disabled={!data}
            className="inline-flex items-center gap-1.5 rounded-md border border-border bg-card px-3 py-1.5 text-xs font-medium hover:bg-muted disabled:opacity-50"
          >
            <Download className="size-3.5" />
            Export CSV
          </button>
        }
      />

      <div className="mb-4 flex flex-wrap items-center gap-2">
        <SegmentedTabs
          ariaLabel="Range"
          items={RANGE_OPTIONS}
          value={range}
          onValueChange={applyRange}
        />
        {showCustom ? (
          <div className="flex items-center gap-2">
            <input
              type="datetime-local"
              value={customFrom.slice(0, 16)}
              onChange={(e) => setCustomFrom(new Date(e.target.value).toISOString())}
              className="rounded-md border border-border bg-card px-2 py-1 text-xs"
            />
            <span className="text-xs text-muted-foreground">to</span>
            <input
              type="datetime-local"
              value={customTo.slice(0, 16)}
              onChange={(e) => setCustomTo(new Date(e.target.value).toISOString())}
              className="rounded-md border border-border bg-card px-2 py-1 text-xs"
            />
            <button
              type="button"
              onClick={applyCustom}
              className="rounded-md border border-border bg-card px-3 py-1 text-xs font-medium hover:bg-muted"
            >
              Apply
            </button>
          </div>
        ) : null}
      </div>

      {overview.isLoading ? <LoadingRows rows={6} /> : null}
      {overview.error ? (
        <ErrorState message={errorMessage(overview.error)} onRetry={() => overview.refetch()} />
      ) : null}

      {data ? (
        <>
          <Panel className="mb-4">
            <PanelHeader>Needs attention</PanelHeader>
            <PanelBody className="flex flex-col gap-2">
              {data.needs_attention.length === 0 ? (
                <p className="text-sm text-muted-foreground">Nothing needs attention in this range.</p>
              ) : (
                data.needs_attention.map((item) => (
                  <div
                    key={item.id}
                    className="flex flex-wrap items-center gap-3 rounded-md border border-border bg-card/40 px-3 py-2"
                  >
                    <StatusBadge status={item.status} />
                    <div className="min-w-0 flex-1">
                      <p className="truncate text-[13px] font-medium">{item.event_type}</p>
                      <p className="truncate font-mono text-[11px] text-muted-foreground">{item.endpoint_url}</p>
                    </div>
                    <span className="font-mono text-[11px] text-muted-foreground">
                      {item.last_error ?? (item.last_response_code ? `HTTP ${item.last_response_code}` : "—")}
                    </span>
                    <span className="font-mono text-[11px] text-muted-foreground">{item.attempts} attempts</span>
                    <button
                      type="button"
                      disabled={replay.isPending}
                      onClick={() => replay.mutate(item.id)}
                      className="inline-flex items-center gap-1 rounded-md border border-border px-2 py-1 text-xs font-medium hover:bg-muted disabled:opacity-50"
                    >
                      <RotateCcw className="size-3" />
                      Replay
                    </button>
                    <Link
                      href={`/projects/${projectId}/deliveries/${item.id}`}
                      className="text-xs text-primary hover:underline"
                    >
                      View
                    </Link>
                  </div>
                ))
              )}
            </PanelBody>
          </Panel>

          <div className="mb-4 grid grid-cols-2 gap-3 md:grid-cols-4 lg:grid-cols-5">
            <Stat label="Events received" value={formatNumber(data.totals.events_received)} delta={pctChange(data.totals.events_received, data.previous.events_received)} />
            <Stat label="Deliveries" value={formatNumber(data.totals.deliveries)} />
            <Stat label="Delivered" value={formatNumber(data.totals.delivered)} />
            <Stat label="Failed" value={formatNumber(data.totals.failed)} />
            <Stat label="In flight" value={formatNumber(data.totals.in_flight)} />
            <Stat label="Success rate" value={formatRate(data.totals.success_rate)} delta={ppChange(data.totals.success_rate, data.previous.success_rate)} />
            <Stat label="p95 duration" value={formatMs(data.totals.p95_duration_ms)} delta={pctChange(data.totals.p95_duration_ms, data.previous.p95_duration_ms)} />
            <Stat label="Backlog" value={formatNumber(data.totals.backlog)} hint="current queue" />
            <Stat label="First try" value={formatNumber(data.totals.delivered_first_try)} />
            <Stat label="After retry" value={formatNumber(data.totals.delivered_after_retry)} />
          </div>

          <Panel className="mb-4">
            <PanelHeader>Deliveries over time</PanelHeader>
            <PanelBody>
              {dailyByDate.length === 0 ? (
                <EmptyState title="No data" description="No deliveries in this range." />
              ) : (
                <div className="h-[260px] w-full">
                  <ResponsiveContainer width="100%" height="100%">
                    <LineChart data={dailyByDate} margin={{ top: 8, right: 12, left: 0, bottom: 0 }}>
                      <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
                      <XAxis dataKey="date" tick={{ fontSize: 11 }} />
                      <YAxis tick={{ fontSize: 11 }} />
                      <Tooltip />
                      <Legend />
                      {data.endpoints.map((ep, idx) => (
                        <Line
                          key={ep.endpoint_id}
                          type="monotone"
                          dataKey={`s${idx}`}
                          name={ep.url}
                          stroke={`var(--color-series-${(idx % 4) + 1}, var(--color-primary))`}
                          strokeWidth={2}
                          dot={false}
                        />
                      ))}
                    </LineChart>
                  </ResponsiveContainer>
                </div>
              )}
            </PanelBody>
          </Panel>

          <Panel className="mb-4">
            <PanelHeader>Endpoints</PanelHeader>
            <PanelBody className="flex flex-col gap-2">
              {data.endpoints.length === 0 ? (
                <EmptyState title="No endpoints" description="No deliveries for endpoints in this range." />
              ) : (
                data.endpoints.map((ep) => {
                  const max = Math.max(...data.endpoints.map((e) => e.deliveries), 1)
                  const share = ep.deliveries / max
                  return (
                    <div key={ep.endpoint_id} className="flex items-center gap-3">
                      <div className="min-w-0 flex-1">
                        <p className="truncate font-mono text-[12px]">{ep.url}</p>
                        <div className="mt-1 h-1.5 w-full overflow-hidden rounded-full bg-muted">
                          <div
                            className="h-full rounded-full bg-primary"
                            style={{ width: `${Math.max(2, share * 100)}%` }}
                          />
                        </div>
                      </div>
                      <span className="font-mono text-[11px] tabular-nums text-muted-foreground">
                        {formatNumber(ep.deliveries)}
                      </span>
                      <span className="font-mono text-[11px] tabular-nums text-muted-foreground">
                        {formatRate(ep.success_rate)}
                      </span>
                      <span className="font-mono text-[11px] tabular-nums text-muted-foreground">
                        {formatMs(ep.p95_duration_ms)}
                      </span>
                    </div>
                  )
                })
              )}
            </PanelBody>
          </Panel>

          <Panel className="mb-4">
            <PanelHeader>Outcomes</PanelHeader>
            <PanelBody>
              {(() => {
                const total = data.totals.deliveries || 1
                const items = [
                  { label: "Delivered first try", value: data.totals.delivered_first_try },
                  { label: "Delivered after retry", value: data.totals.delivered_after_retry },
                  { label: "Failed", value: data.totals.failed },
                  { label: "In flight", value: data.totals.in_flight },
                ]
                return (
                  <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
                    {items.map((item) => (
                      <div key={item.label} className="flex flex-col gap-1">
                        <span className="text-xs text-muted-foreground">{item.label}</span>
                        <span className="font-mono text-lg font-medium tabular-nums">{formatNumber(item.value)}</span>
                        <span className="font-mono text-[11px] text-muted-foreground">
                          {((item.value / total) * 100).toFixed(1)}%
                        </span>
                      </div>
                    ))}
                  </div>
                )
              })()}
            </PanelBody>
          </Panel>

          <Panel>
            <PanelHeader>Status counts</PanelHeader>
            <PanelBody>
              <div className="flex flex-wrap items-center gap-3">
                <span className="font-mono text-xs">All {formatNumber(data.status_counts.all)}</span>
                <span className="font-mono text-xs">Needs replay {formatNumber(data.status_counts.needs_replay)}</span>
                <span className="font-mono text-xs">Retrying {formatNumber(data.status_counts.retrying)}</span>
                <span className="font-mono text-xs">In flight {formatNumber(data.status_counts.in_flight)}</span>
                <span className="font-mono text-xs">Delivered {formatNumber(data.status_counts.delivered)}</span>
              </div>
            </PanelBody>
          </Panel>
        </>
      ) : null}
    </>
  )
}
