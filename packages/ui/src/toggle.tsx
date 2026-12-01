"use client"

import { Switch as SwitchPrimitive } from "@base-ui/react/switch"
import { cn } from "@cove/ui/lib/utils"

function Toggle({
  checked,
  onCheckedChange,
  label,
  disabled,
  className,
}: {
  checked: boolean
  onCheckedChange: (checked: boolean) => void
  label: string
  disabled?: boolean
  className?: string
}) {
  return (
    <SwitchPrimitive.Root
      data-slot="toggle"
      checked={checked}
      onCheckedChange={onCheckedChange}
      disabled={disabled}
      aria-label={label}
      className={cn(
        "relative inline-flex h-4 w-7 shrink-0 items-center rounded-full transition-colors outline-none",
        "disabled:cursor-not-allowed disabled:opacity-50",
        "focus-visible:ring-[3px] focus-visible:ring-ring/50",
        checked ? "bg-primary" : "bg-border",
        className,
      )}
    >
      <SwitchPrimitive.Thumb
        data-slot="toggle-thumb"
        className={cn(
          "block size-3 rounded-full bg-white transition-transform",
          checked ? "translate-x-3.5" : "translate-x-0.5",
        )}
      />
    </SwitchPrimitive.Root>
  )
}

export { Toggle }
