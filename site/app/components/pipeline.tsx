import { CornerMarks } from "@/app/components/corner-marks";

const stages = [
  {
    id: "01",
    title: "API",
    description:
      "POST /api/v1/events validates the payload and the Idempotency-Key.",
  },
  {
    id: "02",
    title: "Outbox",
    description:
      "Event, deliveries, and outbox rows commit in one database transaction.",
  },
  {
    id: "03",
    title: "Dispatcher",
    description:
      "Committed outbox rows are relayed to Asynq over Redis — recoverable if Redis is down.",
  },
  {
    id: "04",
    title: "Worker",
    description:
      "SSRF-checks the destination, signs the raw body, fires the request with bounded timeouts.",
  },
  {
    id: "05",
    title: "Endpoint",
    description:
      "Your handler verifies the signature and returns 2xx. Anything else re-enters the retry curve.",
  },
];

const stream = [
  {
    time: "10:00:00.012",
    head: "event.order.created",
    tail: "9f0a… → 2 deliveries",
    tone: "term-ink",
  },
  {
    time: "10:00:00.041",
    head: "delivery.4c1b…",
    tail: "pending → processing",
    tone: "term-amber",
  },
  {
    time: "10:00:00.198",
    head: "delivery.4c1b…",
    tail: "POST https://api.example.com/hooks",
    tone: "term-ink",
  },
  {
    time: "10:00:00.412",
    head: "delivery.4c1b…",
    tail: "← 200  delivered",
    tone: "term-green",
  },
  {
    time: "10:00:00.418",
    head: "delivery.77de…",
    tail: "← 503  retry_scheduled (5s)",
    tone: "term-red",
  },
  {
    time: "10:00:01.424",
    head: "delivery.77de…",
    tail: "← 200  delivered",
    tone: "term-green",
  },
];

export function Pipeline() {
  return (
    <section id="pipeline" className="relative scroll-mt-20 border-b border-border">
      <CornerMarks />
      <div className="mx-auto max-w-[1152px] px-3 py-16 md:py-24">
        <p className="eyebrow">Delivery pipeline</p>
        <h2 className="mt-4 max-w-[820px] text-[1.75rem] leading-[1.15] font-medium tracking-[-0.025em] text-balance md:text-[2.25rem] md:leading-[1.1] md:tracking-[-0.03em]">
          One transaction in, one guaranteed delivery out.{" "}
          <span className="text-muted-foreground">
            Your database is the source of truth. The queue is just transport.
          </span>
        </h2>

        <div className="mt-12 overflow-hidden rounded-xl border border-border bg-card shadow-[0_1px_0_rgba(22,33,29,0.04)]">
          <div className="grid-field">
            <div className="grid gap-px bg-border grid-cols-1 lg:grid-cols-5">
              {stages.map((stage) => (
                <div
                  key={stage.id}
                  className="group relative flex flex-col gap-3 bg-card/95 p-6 backdrop-blur-[1px] transition-colors hover:bg-secondary/60"
                >
                  <span
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-0 text-primary"
                  >
                    <span className="absolute font-mono text-base leading-none opacity-0 transition-[opacity,transform] duration-150 ease-out top-2 left-2 translate-x-1 translate-y-1 group-hover:translate-x-0 group-hover:translate-y-0 group-hover:opacity-100">
                      ⌜
                    </span>
                    <span className="absolute font-mono text-base leading-none opacity-0 transition-[opacity,transform] duration-150 ease-out top-2 right-2 -translate-x-1 translate-y-1 group-hover:translate-x-0 group-hover:translate-y-0 group-hover:opacity-100">
                      ⌝
                    </span>
                    <span className="absolute font-mono text-base leading-none opacity-0 transition-[opacity,transform] duration-150 ease-out bottom-2 left-2 translate-x-1 -translate-y-1 group-hover:translate-x-0 group-hover:translate-y-0 group-hover:opacity-100">
                      ⌞
                    </span>
                    <span className="absolute font-mono text-base leading-none opacity-0 transition-[opacity,transform] duration-150 ease-out bottom-2 right-2 -translate-x-1 -translate-y-1 group-hover:translate-x-0 group-hover:translate-y-0 group-hover:opacity-100">
                      ⌟
                    </span>
                  </span>
                  <span className="font-mono text-xs text-muted-foreground">
                    {stage.id}
                  </span>
                  <span className="font-mono text-sm font-medium text-primary">
                    {stage.title}
                  </span>
                  <p className="text-sm leading-relaxed text-muted-foreground">
                    {stage.description}
                  </p>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
