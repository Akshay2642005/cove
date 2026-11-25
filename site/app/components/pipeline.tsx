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
    <section id="pipeline" className="relative scroll-mt-20 border-b border-dashed border-border">
      <CornerMarks />
      <div className="mx-auto max-w-[1280px] px-5 py-20 sm:px-8 md:py-28 lg:px-14">
        <p className="eyebrow">03 / pipeline</p>
        <h2 className="mt-5 max-w-[880px] font-heading text-[28px] leading-[1.05] font-normal tracking-tight text-balance md:text-[40px]">
          One transaction in, one guaranteed delivery out.{" "}
          <span className="text-muted-foreground">
            Your database is the source of truth. The queue is just transport.
          </span>
        </h2>

        <div className="panel mt-12 overflow-hidden">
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
                  <span className="font-mono text-[13px] font-medium uppercase tracking-[0.08em] text-primary">
                    {stage.title}
                  </span>
                  <p className="text-[13px] leading-relaxed text-muted-foreground">
                    {stage.description}
                  </p>
                </div>
              ))}
            </div>
          </div>
        </div>

        <div className="terminal mt-6">
          <div className="terminal-titlebar">
            <span className="terminal-dot" />
            <span className="terminal-dot" />
            <span className="terminal-dot" />
            <span className="ml-2 font-mono text-[11px] tracking-[0.08em] text-muted-foreground">
              cove · delivery stream
            </span>
          </div>
          <div className="terminal-body">
            {stream.map((line) => (
              <div
                key={`${line.time}-${line.head}`}
                className="flex flex-col gap-0.5 py-1 sm:flex-row sm:items-baseline sm:gap-4"
              >
                <span className="font-mono text-[11px] text-hr-dim sm:w-24 sm:shrink-0">
                  {line.time}
                </span>
                <span className={`font-mono text-[12px] ${line.tone}`}>
                  {line.head}
                </span>
                <span className="font-mono text-[12px] text-hr-dim sm:ml-auto sm:text-right">
                  {line.tail}
                </span>
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}
