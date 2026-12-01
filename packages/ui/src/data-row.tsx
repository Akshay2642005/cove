import * as React from "react"
import { cn } from "@cove/ui/lib/utils"

function DataRow({
  columns,
  header = false,
  className,
  style,
  ...props
}: React.ComponentProps<"div"> & { columns: string; header?: boolean }) {
  return (
    <div
      data-slot="data-row"
      data-header={header || undefined}
      className={cn(
        "grid min-h-10 items-center gap-3 rounded-[6px] border-t border-border px-2 text-[13px]",
        header
          ? "min-h-8 border-t-0 text-xs text-muted-foreground"
          : "hover:bg-muted/60",
        className,
      )}
      style={{ gridTemplateColumns: columns, ...style }}
      {...props}
    />
  )
}

export { DataRow }
