import * as React from "react"
import { cn } from "@cove/ui/lib/utils"

type DeltaTone = "up" | "down" | "flat"

const deltaToneClass: Record<DeltaTone, string> = {
  up: "text-success",
  down: "text-danger",
  flat: "text-warning",
}

export interface StatProps extends Omit<React.ComponentProps<"div">, "children"> {
  label: string
  value: string
  hint?: string
  delta?: { value: string; tone: DeltaTone }
  /** Render without the bordered card shell, when the parent already draws it. */
  bare?: boolean
}

function Stat({ label, value, hint, delta, bare = false, className, ...props }: StatProps) {
  return (
    <div
      data-slot="stat"
      className={cn(
        "flex flex-col gap-1",
        !bare && "rounded-lg border border-border bg-card px-3 py-2.5",
        className,
      )}
      {...props}
    >
      <span className="text-xs text-muted-foreground">{label}</span>
      <span className="flex items-baseline gap-2">
        <span className="font-mono text-xl leading-none font-medium tabular-nums">{value}</span>
        {delta ? (
          <span className={cn("font-mono text-[11px] tabular-nums", deltaToneClass[delta.tone])}>
            {delta.value}
          </span>
        ) : null}
      </span>
      {hint ? <span className="text-[11px] text-muted-foreground">{hint}</span> : null}
    </div>
  )
}

export { Stat }
