import type { ReactNode } from "react"

export function TableShell({ children }: { children: ReactNode }) {
  return (
    <div className="overflow-hidden rounded-lg border border-border bg-card">
      <div className="overflow-x-auto">{children}</div>
    </div>
  )
}

export function Table({ children }: { children: ReactNode }) {
  return <table className="w-full min-w-[640px] text-left text-sm">{children}</table>
}

export function Th({ children, className }: { children?: ReactNode; className?: string }) {
  return (
    <th
      className={`border-b border-border px-4 py-2.5 font-mono text-[11px] font-medium tracking-[0.1em] text-muted-foreground uppercase ${className ?? ""}`}
    >
      {children}
    </th>
  )
}

export function Td({ children, className }: { children?: ReactNode; className?: string }) {
  return <td className={`px-4 py-3 align-middle ${className ?? ""}`}>{children}</td>
}

export function Tr({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <tr className={`border-b border-border/70 last:border-0 hover:bg-muted/40 ${className ?? ""}`}>
      {children}
    </tr>
  )
}
