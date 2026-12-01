"use client"

import { cn } from "@cove/ui/lib/utils"

export interface SegmentedTabItem {
  value: string
  label: string
  count?: number | string
}

function SegmentedTabs({
  items,
  value,
  onValueChange,
  ariaLabel,
  className,
}: {
  items: SegmentedTabItem[]
  value: string
  onValueChange: (value: string) => void
  ariaLabel: string
  className?: string
}) {
  return (
    <div
      data-slot="segmented-tabs"
      role="group"
      aria-label={ariaLabel}
      className={cn("flex items-center gap-1", className)}
    >
      {items.map((item) => {
        const active = item.value === value
        return (
          <button
            key={item.value}
            type="button"
            aria-pressed={active}
            onClick={() => onValueChange(item.value)}
            className={cn(
              "inline-flex items-center gap-1.5 rounded-[6px] px-2.5 py-[3px] text-xs font-medium whitespace-nowrap transition-colors",
              "focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none",
              active ? "bg-muted text-foreground" : "text-muted-foreground hover:bg-muted hover:text-foreground",
            )}
          >
            {item.label}
            {item.count !== undefined ? (
              <span className="font-mono text-[11px] tabular-nums text-muted-foreground">{item.count}</span>
            ) : null}
          </button>
        )
      })}
    </div>
  )
}

export { SegmentedTabs }
