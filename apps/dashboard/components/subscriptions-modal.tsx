"use client"

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import { Button } from "@cove/ui"
import { CopyButton } from "@/components/copy-button"
import { Field, inputClass } from "@/components/form"
import { Modal } from "@/components/modal"
import { ErrorState, LoadingRows } from "@/components/states"
import { useProjectClient } from "@/lib/api"
import type { Endpoint } from "@cove/api-client"

export function SubscriptionsModal({
  projectId,
  endpoint,
  onClose,
}: {
  projectId: string
  endpoint: Endpoint | null
  onClose: () => void
}) {
  const client = useProjectClient(projectId)
  const queryClient = useQueryClient()
  const [draft, setDraft] = useState<{ endpointId: string; value: string } | null>(null)

  const subscriptions = useQuery({
    queryKey: ["subscriptions", projectId, endpoint?.id],
    queryFn: () => client.endpoints.subscriptions.list(endpoint!.id),
    enabled: Boolean(endpoint),
  })

  const loaded = subscriptions.data?.data.map((item) => item.event_type).join("\n") ?? ""
  const value =
    draft !== null && draft.endpointId === endpoint?.id ? draft.value : loaded
  const setValue = (next: string) => setDraft({ endpointId: endpoint!.id, value: next })

  const save = useMutation({
    mutationFn: () => {
      const eventTypes = value
        .split(/[\n,]/)
        .map((item) => item.trim())
        .filter(Boolean)
      return client.endpoints.subscriptions.replace(endpoint!.id, eventTypes)
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["subscriptions", projectId, endpoint?.id] })
      setDraft(null)
      onClose()
    },
  })

  return (
    <Modal
      open={Boolean(endpoint)}
      onClose={onClose}
      title="Event subscriptions"
      description={
        endpoint
          ? "Only these event types are delivered to this endpoint. One per line."
          : undefined
      }
    >
      {subscriptions.isLoading ? <LoadingRows rows={3} /> : null}
      {subscriptions.error ? (
        <ErrorState message="Failed to load subscriptions" onRetry={() => subscriptions.refetch()} />
      ) : null}
      <form
        className="space-y-4"
        onSubmit={(event) => {
          event.preventDefault()
          save.mutate()
        }}
      >
        <Field label="Event types" hint="Leave empty to stop all deliveries to this endpoint.">
          <textarea
            className={`${inputClass} h-40 resize-y py-2 font-mono text-[13px]`}
            placeholder={"order.created\ninvoice.paid"}
            value={value}
            onChange={(event) => setValue(event.target.value)}
          />
        </Field>
        <p className="text-xs text-muted-foreground">
          {endpoint ? (
            <span className="inline-flex items-center gap-2">
              Endpoint <CopyButton value={endpoint.id} label={endpoint.id.slice(0, 8)} />
            </span>
          ) : null}
        </p>
        {save.error ? (
          <p className="text-sm text-danger">
            {save.error instanceof Error ? save.error.message : "Failed to save"}
          </p>
        ) : null}
        <div className="flex justify-end gap-2">
          <Button type="button" variant="outline" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" size="sm" disabled={save.isPending}>
            {save.isPending ? "Saving..." : "Save subscriptions"}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
