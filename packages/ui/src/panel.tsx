import * as React from "react"
import { cn } from "@cove/ui/lib/utils"

type PanelVariant = "card" | "surface"

function Panel({
  className,
  variant = "card",
  ...props
}: React.ComponentProps<"div"> & { variant?: PanelVariant }) {
  return (
    <div
      data-slot="panel"
      data-variant={variant}
      className={cn(
        "flex flex-col border border-border bg-card",
        variant === "surface" ? "rounded-xl" : "rounded-lg",
        className,
      )}
      {...props}
    />
  )
}

function PanelHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="panel-header"
      className={cn("flex items-center gap-2 px-3.5 py-2.5 text-[13px] font-semibold", className)}
      {...props}
    />
  )
}

function PanelBody({ className, ...props }: React.ComponentProps<"div">) {
  return <div data-slot="panel-body" className={cn("px-3.5 py-3.5", className)} {...props} />
}

function PanelFooter({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="panel-footer"
      className={cn("border-t border-border px-3.5 py-2.5 text-xs text-muted-foreground", className)}
      {...props}
    />
  )
}

export { Panel, PanelHeader, PanelBody, PanelFooter }
