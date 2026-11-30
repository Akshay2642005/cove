"use client"

import type { ReactNode } from "react"

export function Field({
  label,
  hint,
  children,
}: {
  label: string
  hint?: string
  children: ReactNode
}) {
  return (
    <label className="block">
      <span className="mb-1.5 block font-mono text-[11px] tracking-[0.1em] text-muted-foreground uppercase">
        {label}
      </span>
      {children}
      {hint ? <span className="mt-1 block text-xs text-muted-foreground">{hint}</span> : null}
    </label>
  )
}

export const inputClass =
  "h-9 w-full rounded-md border border-input bg-background px-3 text-sm outline-none placeholder:text-muted-foreground/60 focus:border-ring focus:ring-2 focus:ring-ring/20"

export const monoInputClass = `${inputClass} font-mono text-[13px]`

export function Pagination({
  page,
  limit,
  total,
  totalPages,
  onChange,
}: {
  page: number
  limit: number
  total: number
  totalPages: number
  onChange: (page: number) => void
}) {
  return (
    <div className="mt-3 flex items-center justify-between text-xs text-muted-foreground">
      <span className="font-mono">
        {total === 0 ? "0" : `${(page - 1) * limit + 1}–${Math.min(page * limit, total)}`} of {total}
      </span>
      <div className="flex items-center gap-2">
        <button
          className="rounded-md border border-border px-2.5 py-1 disabled:opacity-40"
          onClick={() => onChange(page - 1)}
          disabled={page <= 1}
        >
          Previous
        </button>
        <span className="font-mono">
          {page} / {Math.max(totalPages, 1)}
        </span>
        <button
          className="rounded-md border border-border px-2.5 py-1 disabled:opacity-40"
          onClick={() => onChange(page + 1)}
          disabled={page >= totalPages}
        >
          Next
        </button>
      </div>
    </div>
  )
}
