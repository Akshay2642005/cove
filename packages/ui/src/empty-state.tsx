import type { ReactNode } from "react"
import { cn } from "@cove/ui/lib/utils"

function EmptyState({
  title,
  description,
  action,
  tone = "default",
  className,
}: {
  title: string
  description?: string
  action?: ReactNode
  tone?: "default" | "error"
  className?: string
}) {
  return (
    <div
      data-slot="empty-state"
      data-tone={tone}
      className={cn(
        "flex flex-col items-center justify-center gap-2 rounded-lg border border-dashed px-6 py-8 text-center",
        tone === "error" ? "border-danger/40 text-danger" : "border-border",
        className,
      )}
    >
      <p className="text-[13px] font-medium">{title}</p>
      {description ? (
        <p className="max-w-sm text-xs text-muted-foreground">{description}</p>
      ) : null}
      {action ? <div className="mt-1">{action}</div> : null}
    </div>
  )
}

export { EmptyState }
