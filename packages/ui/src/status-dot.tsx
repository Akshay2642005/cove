import type { DeliveryStatus } from "@cove/api-client"
import { cn } from "@cove/ui/lib/utils"
import { statusLabel } from "./status"

/**
 * The design's status shapes: dashed for queued, a spinner for sending, a half
 * dial for retrying, and a filled dot with an inset ring for terminal states.
 */
function StatusDot({
  status,
  className,
}: {
  status: DeliveryStatus
  className?: string
}) {
  return (
    <span
      data-slot="status-dot"
      data-status={status}
      aria-hidden="true"
      title={statusLabel[status]}
      className={cn("inline-block size-3 shrink-0 rounded-full border-[1.5px]", className, {
        "border-dashed border-muted-foreground": status === "pending",
        "border-primary border-t-transparent": status === "processing",
        "border-success bg-success shadow-[inset_0_0_0_2px_var(--color-card)]": status === "delivered",
        "border-warning bg-[conic-gradient(var(--color-warning)_0deg_180deg,transparent_180deg_360deg)]":
          status === "retry_scheduled",
        "border-danger bg-danger shadow-[inset_0_0_0_2px_var(--color-card)]": status === "failed",
      })}
    />
  )
}

export { StatusDot }
