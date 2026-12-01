import type { DeliveryStatus } from "@cove/api-client"
import { cn } from "@cove/ui/lib/utils"
import { statusLabel } from "./status"

type BadgeStatus = DeliveryStatus | "enabled" | "disabled"

const badgeClass: Record<BadgeStatus, string> = {
  failed: "bg-warning/16 text-warning",
  retry_scheduled: "bg-warning/10 text-warning",
  processing: "bg-primary/14 text-primary",
  pending: "bg-muted text-muted-foreground",
  delivered: "text-muted-foreground",
  enabled: "bg-success/14 text-success",
  disabled: "bg-muted text-muted-foreground",
}

const badgeLabel: Record<BadgeStatus, string> = {
  ...statusLabel,
  enabled: "Enabled",
  disabled: "Disabled",
}

function StatusBadge({ status, className }: { status: BadgeStatus; className?: string }) {
  return (
    <span
      data-slot="status-badge"
      data-status={status}
      className={cn(
        "inline-flex h-[18px] shrink-0 items-center rounded-[4px] px-1.5 text-[11px] font-medium whitespace-nowrap",
        badgeClass[status],
        className,
      )}
    >
      {badgeLabel[status]}
    </span>
  )
}

export { StatusBadge }
