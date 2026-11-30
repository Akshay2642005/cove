"use client"

import { AlertTriangle } from "lucide-react"
import { Button } from "@cove/ui"
import { CopyButton } from "@/components/copy-button"
import { Modal } from "@/components/modal"

export function SecretModal({
  secret,
  url,
  onClose,
}: {
  secret: { secret: string; url: string } | null
  url?: string
  onClose: () => void
}) {
  return (
    <Modal
      open={Boolean(secret)}
      onClose={onClose}
      title="Signing secret"
      description="Copy this now. The full secret is shown only once."
    >
      <div className="space-y-4">
        <div className="flex items-start gap-2 rounded-md border border-warning/30 bg-warning/10 p-3 text-xs text-warning">
          <AlertTriangle className="mt-0.5 size-4 shrink-0" />
          <p>
            Use this secret to verify the <code className="font-mono">Cove-Signature</code> header on
            deliveries. Rotating it invalidates the previous secret immediately.
          </p>
        </div>
        {url ?? secret?.url ? (
          <div>
            <p className="mb-1 font-mono text-[11px] tracking-[0.1em] text-muted-foreground uppercase">
              Endpoint
            </p>
            <p className="truncate font-mono text-sm">{url ?? secret?.url}</p>
          </div>
        ) : null}
        <div>
          <p className="mb-1 font-mono text-[11px] tracking-[0.1em] text-muted-foreground uppercase">
            Secret
          </p>
          <div className="flex items-center gap-2 rounded-md border border-border bg-background p-2.5">
            <code className="min-w-0 flex-1 truncate font-mono text-[13px]">{secret?.secret}</code>
            <CopyButton value={secret?.secret ?? ""} />
          </div>
        </div>
        <div className="flex justify-end">
          <Button size="sm" onClick={onClose}>
            Done
          </Button>
        </div>
      </div>
    </Modal>
  )
}
