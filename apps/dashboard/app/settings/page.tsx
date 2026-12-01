"use client"

import { useUser } from "@clerk/nextjs"
import { ExternalLink, ShieldCheck, Terminal } from "lucide-react"
import { PageHeader } from "@/components/page-header"
import { useApi } from "@/lib/api"

export default function SettingsPage() {
  const { user } = useUser()
  const { baseUrl } = useApi()

  return (
    <div className="px-6 py-5">
      <PageHeader
        eyebrow="Console"
        title="Settings"
        description="Connection and account details for this admin console."
      />

      <div className="grid gap-4 md:grid-cols-2">
        <section className="rounded-lg border border-border bg-card p-5">
          <div className="mb-3 flex items-center gap-2">
            <ShieldCheck className="size-4 text-primary" />
            <h2 className="font-heading text-base">Account</h2>
          </div>
          <dl className="space-y-2 text-sm">
            <div className="flex justify-between gap-4">
              <dt className="text-muted-foreground">Name</dt>
              <dd>{user?.fullName ?? "—"}</dd>
            </div>
            <div className="flex justify-between gap-4">
              <dt className="text-muted-foreground">Email</dt>
              <dd className="truncate">{user?.primaryEmailAddress?.emailAddress ?? "—"}</dd>
            </div>
            <div className="flex justify-between gap-4">
              <dt className="text-muted-foreground">User ID</dt>
              <dd className="max-w-[220px] truncate font-mono text-xs">{user?.id ?? "—"}</dd>
            </div>
          </dl>
          <p className="mt-4 text-xs text-muted-foreground">
            Authentication is handled by Clerk. Manage your profile from the avatar menu in the
            sidebar.
          </p>
        </section>

        <section className="rounded-lg border border-border bg-card p-5">
          <div className="mb-3 flex items-center gap-2">
            <Terminal className="size-4 text-primary" />
            <h2 className="font-heading text-base">API connection</h2>
          </div>
          <p className="mb-1 font-mono text-[11px] tracking-[0.1em] text-muted-foreground uppercase">
            Base URL
          </p>
          <code className="block break-all rounded-md border border-border bg-background p-2.5 font-mono text-[13px]">
            {baseUrl}
          </code>
          <p className="mt-3 text-xs text-muted-foreground">
            Set <code className="font-mono">NEXT_PUBLIC_API_URL</code> to point the console at a
            different backend. The server allows this origin through{" "}
            <code className="font-mono">COVE_SERVER__CORS_ALLOWED_ORIGINS</code>.
          </p>
        </section>

        <section className="rounded-lg border border-border bg-card p-5 md:col-span-2">
          <h2 className="mb-2 font-heading text-base">Sending events</h2>
          <p className="mb-3 text-sm text-muted-foreground">
            Project API keys authenticate ingestion at <code className="font-mono">POST /api/v1/events</code>.
            The <code className="font-mono">X-Cove-Project</code> header scopes all management calls.
          </p>
          <pre className="overflow-x-auto rounded-md border border-border bg-background p-3 font-mono text-[12px]">
{`curl -X POST ${baseUrl}/api/v1/events \\
  -H "Authorization: Bearer <api-key>" \\
  -H "Content-Type: application/json" \\
  -d '{"type":"order.created","data":{"id":"ord_123"}}'`}
          </pre>
          <a
            href={`${baseUrl}/healthz`}
            target="_blank"
            rel="noreferrer"
            className="mt-3 inline-flex items-center gap-1.5 text-xs text-primary hover:underline"
          >
            Check backend health <ExternalLink className="size-3" />
          </a>
        </section>
      </div>
    </div>
  )
}
