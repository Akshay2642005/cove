"use client"

import { Check, Copy } from "lucide-react"
import { useState } from "react"
import { cn } from "@cove/ui/lib/utils"

function CodeBlock({
  code,
  label,
  copyable = false,
  maxHeight,
  className,
}: {
  code: string
  label?: string
  copyable?: boolean
  maxHeight?: number | string
  className?: string
}) {
  const [copied, setCopied] = useState(false)

  async function copy() {
    try {
      await navigator.clipboard.writeText(code)
      setCopied(true)
      setTimeout(() => setCopied(false), 1500)
    } catch {
      // Clipboard access can be denied; leave the state untouched.
    }
  }

  return (
    <div
      data-slot="code-block"
      className={cn("overflow-hidden rounded-[6px] border border-border bg-card", className)}
    >
      {label || copyable ? (
        <div className="flex items-center justify-between gap-2 border-b border-border px-2.5 py-1.5">
          <span className="font-mono text-[11px] text-muted-foreground">{label}</span>
          {copyable ? (
            <button
              type="button"
              onClick={copy}
              className="inline-flex items-center gap-1 rounded-[4px] font-mono text-[11px] text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
            >
              {copied ? <Check className="size-3" /> : <Copy className="size-3" />}
              {copied ? "Copied" : "Copy"}
            </button>
          ) : null}
        </div>
      ) : null}
      <pre
        className="overflow-auto px-2.5 py-2 font-mono text-[11.5px] leading-relaxed"
        style={maxHeight ? { maxHeight } : undefined}
      >
        <code>{code}</code>
      </pre>
    </div>
  )
}

export { CodeBlock }
