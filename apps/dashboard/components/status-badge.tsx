import { cn } from "@cove/ui/lib/utils"
import type { DeliveryStatus } from "@cove/api-client"

const styles: Record<string, string> = {
  delivered: "border-success/30 bg-success/10 text-success",
  pending: "border-warning/30 bg-warning/10 text-warning",
  processing: "border-chart-1/30 bg-chart-1/10 text-chart-1",
  retry_scheduled: "border-warning/30 bg-warning/10 text-warning",
  failed: "border-danger/30 bg-danger/10 text-danger",
  enabled: "border-success/30 bg-success/10 text-success",
  disabled: "border-border bg-muted text-muted-foreground",
}

export function StatusBadge({ status }: { status: DeliveryStatus | "enabled" | "disabled" }) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full border px-2 py-0.5 font-mono text-[11px]",
        styles[status] ?? styles.disabled,
      )}
    >
      <span className="size-1.5 rounded-full bg-current" />
      {status.replace("_", " ")}
    </span>
  )
}
