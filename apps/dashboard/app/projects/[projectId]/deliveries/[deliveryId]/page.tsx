"use client"

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ArrowLeft, ChevronDown, RotateCcw } from "lucide-react"
import Link from "next/link"
import { useParams } from "next/navigation"
import { useState } from "react"
import { Button } from "@cove/ui"
import { CodeBlock } from "@cove/ui"
import { CopyButton } from "@/components/copy-button"
import { Modal } from "@/components/modal"
import { EmptyState, ErrorState, LoadingRows } from "@/components/states"
import { Panel, PanelBody, PanelHeader } from "@cove/ui"
import { StatusBadge } from "@/components/status-badge"
import { StatusDot } from "@cove/ui"
import { useProjectClient } from "@/lib/api"
import { errorMessage, formatDate, shortId } from "@/lib/format"

export default function DeliveryDetailPage() {
  const { projectId, deliveryId } = useParams<{ projectId: string; deliveryId: string }>()
  const client = useProjectClient(projectId)
  const queryClient = useQueryClient()
  const [confirmReplay, setConfirmReplay] = useState(false)
  const [expanded, setExpanded] = useState<Record<string, boolean>>({})

  const delivery = useQuery({
    queryKey: ["delivery", projectId, deliveryId],
    queryFn: () => client.deliveries.get(deliveryId),
    refetchInterval: 15000,
    refetchIntervalInBackground: false,
  })

  const attempts = useQuery({
    queryKey: ["attempts", projectId, deliveryId],
    queryFn: () => client.deliveries.attempts(deliveryId),
    refetchInterval: 15000,
    refetchIntervalInBackground: false,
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

  const totalTime = (() => {
    const list = attempts.data ?? []
    if (list.length === 0) return null
    const first = new Date(list[0].attempted_at).getTime()
    const lastAttempt = list[list.length - 1]
    const end = delivery.data?.delivered_at
      ? new Date(delivery.data.delivered_at).getTime()
      : new Date(lastAttempt.attempted_at).getTime() + lastAttempt.duration_ms
    return Math.max(0, end - first)
  })()

  const lastResponse = (attempts.data ?? []).slice().reverse().find((a) => a.response_body || a.response_status)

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
        <ErrorState message={errorMessage(delivery.error)} onRetry={() => delivery.refetch()} />
      ) : null}

      {delivery.data ? (
        <>
          <div className="mb-6 flex flex-wrap items-start justify-between gap-3">
            <div>
              <div className="flex items-center gap-3">
                <h1 className="font-heading text-2xl tracking-tight">
                  Delivery {shortId(delivery.data.id)}
                </h1>
                <StatusBadge status={delivery.data.status} />
              </div>
              <p className="mt-1 text-sm text-muted-foreground">
                {delivery.data.event_type} · {delivery.data.endpoint_url}
              </p>
            </div>
            <div className="flex items-center gap-2">
              <CopyButton value={delivery.data.id} label="Delivery ID" />
              <Button size="sm" variant="outline" onClick={() => setConfirmReplay(true)}>
                <RotateCcw /> Replay
              </Button>
            </div>
          </div>

          <div className="mb-6 grid grid-cols-2 gap-3 md:grid-cols-4">
            <Panel>
              <PanelBody>
                <p className="text-xs text-muted-foreground">Status</p>
                <div className="mt-1 flex items-center gap-2">
                  <StatusDot status={delivery.data.status} />
                  <span className="font-mono text-sm">{delivery.data.status}</span>
                </div>
              </PanelBody>
            </Panel>
            <Panel>
              <PanelBody>
                <p className="text-xs text-muted-foreground">Attempts</p>
                <p className="mt-1 font-mono text-sm">
                  {delivery.data.attempts}
                </p>
              </PanelBody>
            </Panel>
            <Panel>
              <PanelBody>
                <p className="text-xs text-muted-foreground">Total time</p>
                <p className="mt-1 font-mono text-sm">
                  {totalTime === null ? "—" : `${Math.round(totalTime)}ms`}
                </p>
              </PanelBody>
            </Panel>
            <Panel>
              <PanelBody>
                <p className="text-xs text-muted-foreground">Last response</p>
                <p className="mt-1 font-mono text-sm">
                  {delivery.data.last_response_code ?? "—"}
                </p>
              </PanelBody>
            </Panel>
          </div>

          <div className="mb-6 grid gap-x-8 rounded-lg border border-border bg-card px-4 py-2 md:grid-cols-2">
            <Meta label="Event" value={
              <Link href={`/projects/${projectId}/events/${delivery.data.event_id}`} className="font-mono text-sm text-primary hover:underline">
                {delivery.data.event_type} · {shortId(delivery.data.event_id)}
              </Link>
            } />
            <Meta label="Endpoint" value={<span className="font-mono text-sm">{delivery.data.endpoint_url}</span>} />
            <Meta label="Attempts" value={<span className="font-mono">{delivery.data.attempts}</span>} />
            <Meta label="Next attempt" value={<span className="font-mono text-sm">{formatDate(delivery.data.next_attempt_at)}</span>} />
            <Meta label="Last response" value={<span className="font-mono">{delivery.data.last_response_code ?? "—"}</span>} />
            <Meta label="Delivered at" value={<span className="font-mono text-sm">{formatDate(delivery.data.delivered_at)}</span>} />
            <Meta label="Last error" value={<span className="font-mono text-sm text-danger">{delivery.data.last_error ?? "—"}</span>} />
            <Meta label="Created" value={<span className="font-mono text-sm">{formatDate(delivery.data.created_at)}</span>} />
            <Meta label="Replay of" value={
              delivery.data.replay_of_delivery_id ? (
                <Link href={`/projects/${projectId}/deliveries/${delivery.data.replay_of_delivery_id}`} className="font-mono text-sm text-primary hover:underline">
                  {shortId(delivery.data.replay_of_delivery_id)}
                </Link>
              ) : <span className="text-muted-foreground">—</span>
            } />
          </div>

          <section className="mb-6">
            <h2 className="mb-2 font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
              Attempts
            </h2>
            {attempts.isLoading ? <LoadingRows rows={2} /> : null}
            {attempts.error ? <ErrorState message={errorMessage(attempts.error)} onRetry={() => attempts.refetch()} /> : null}
            {attempts.data && attempts.data.length === 0 ? (
              <EmptyState title="No attempts recorded" description="The worker has not tried this delivery yet." />
            ) : null}
            {attempts.data && attempts.data.length > 0 ? (
              <div className="flex flex-col gap-2">
                {attempts.data.map((a) => {
                  const open = expanded[a.id] ?? false
                  return (
                    <Panel key={a.id}>
                      <PanelHeader>
                        <button
                          type="button"
                          onClick={() => setExpanded((p) => ({ ...p, [a.id]: !open }))}
                          className="flex flex-1 items-center gap-2 text-left"
                        >
                          <ChevronDown className={`size-3.5 transition-transform ${open ? "rotate-180" : ""}`} />
                          <span className="font-mono text-[12px]">Attempt {a.attempt_number}</span>
                          <span className="font-mono text-[11px] text-muted-foreground">
                            {a.response_status ?? "—"} · {a.duration_ms}ms
                          </span>
                          <span className="ml-auto font-mono text-[11px] text-muted-foreground">
                            {formatDate(a.attempted_at)}
                          </span>
                          {a.is_replay ? <span className="text-[10px] text-muted-foreground">replay</span> : null}
                        </button>
                      </PanelHeader>
                      {open ? (
                        <PanelBody>
                          {a.error ? <p className="mb-2 font-mono text-xs text-danger">{a.error}</p> : null}
                          {a.response_body ? (
                            <CodeBlock code={a.response_body} label="Response body" maxHeight={160} />
                          ) : (
                            <p className="text-xs text-muted-foreground">No response body stored.</p>
                          )}
                        </PanelBody>
                      ) : null}
                    </Panel>
                  )
                })}
              </div>
            ) : null}
          </section>

          <section>
            <h2 className="mb-2 font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
              Last stored response
            </h2>
            {lastResponse?.response_body ? (
              <CodeBlock code={lastResponse.response_body} label="Response body" copyable maxHeight={200} />
            ) : (
              <EmptyState title="No response stored" description="The worker has not recorded a response body yet." />
            )}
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
