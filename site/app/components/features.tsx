import {
  Activity,
  Gauge,
  GlobeLock,
  KeyRound,
  RefreshCw,
  RotateCcw,
  ShieldCheck,
} from "lucide-react";

import { CornerMarks } from "@/app/components/corner-marks";

const features = [
  {
    icon: ShieldCheck,
    title: "Cryptographic signatures",
    description:
      "Every delivery is signed so your endpoints can verify it came from you. Rotate signing secrets per endpoint without downtime.",
  },
  {
    icon: RotateCcw,
    title: "Retries with backoff",
    description:
      "Up to eight attempts on an exponential schedule with jitter, so a struggling endpoint is never overwhelmed by traffic.",
  },
  {
    icon: KeyRound,
    title: "Idempotent publishing",
    description:
      "Retry a publish safely. Submitting the same key returns the original event — never a duplicate in your system.",
  },
  {
    icon: RefreshCw,
    title: "Manual replay",
    description:
      "Re-send any failed delivery from its complete history with a single request. Nothing is ever lost.",
  },
  {
    icon: GlobeLock,
    title: "SSRF protection",
    description:
      "Destination URLs are validated before every attempt. Redirects are disabled by default, and connection targets are checked.",
  },
  {
    icon: Gauge,
    title: "Full observability",
    description:
      "Traces and metrics for every hop — publish, dispatch, and delivery — with structured logs you can search by request ID.",
  },
];

export function Features() {
  return (
    <section id="security" className="relative border-b border-border scroll-mt-20">
      <CornerMarks />
      <div className="mx-auto max-w-[1152px] px-3 py-16 md:py-24">
        <p className="eyebrow">Built for production</p>
        <h2 className="mt-4 max-w-[820px] text-[1.75rem] leading-[1.15] font-medium tracking-[-0.025em] text-balance md:text-[2.25rem] md:leading-[1.1] md:tracking-[-0.03em]">
          Everything you need for reliable delivery.{" "}
          <span className="text-muted-foreground">
            Signing, retries, idempotency, replay, and protection — built into
            every request.
          </span>
        </h2>

        <div className="mt-12 overflow-hidden rounded-xl border border-border shadow-[0_1px_0_rgba(22,33,29,0.04)]">
          <div className="grid gap-px bg-border md:grid-cols-2 lg:grid-cols-3">
            {features.map((feature) => {
              const Icon = feature.icon;
              return (
                <div
                  key={feature.title}
                  className="group relative flex flex-col gap-3 bg-card p-7 transition-colors hover:bg-secondary/60"
                >
                  <span
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-0 text-primary"
                  >
                    <span className="absolute font-mono text-base leading-none opacity-0 transition-[opacity,transform] duration-150 ease-out top-3 left-3 translate-x-1 translate-y-1 group-hover:translate-x-0 group-hover:translate-y-0 group-hover:opacity-100">
                      ⌜
                    </span>
                    <span className="absolute font-mono text-base leading-none opacity-0 transition-[opacity,transform] duration-150 ease-out top-3 right-3 -translate-x-1 translate-y-1 group-hover:translate-x-0 group-hover:translate-y-0 group-hover:opacity-100">
                      ⌝
                    </span>
                    <span className="absolute font-mono text-base leading-none opacity-0 transition-[opacity,transform] duration-150 ease-out bottom-3 left-3 translate-x-1 -translate-y-1 group-hover:translate-x-0 group-hover:translate-y-0 group-hover:opacity-100">
                      ⌞
                    </span>
                    <span className="absolute font-mono text-base leading-none opacity-0 transition-[opacity,transform] duration-150 ease-out bottom-3 right-3 -translate-x-1 -translate-y-1 group-hover:translate-x-0 group-hover:translate-y-0 group-hover:opacity-100">
                      ⌟
                    </span>
                  </span>
                  <span className="flex size-9 items-center justify-center rounded-lg border border-border bg-card text-primary">
                    <Icon data-icon="inline-start" aria-hidden="true" />
                  </span>
                  <h3 className="font-mono text-sm font-medium">
                    {feature.title}
                  </h3>
                  <p className="text-sm leading-relaxed text-muted-foreground">
                    {feature.description}
                  </p>
                </div>
              );
            })}
          </div>
        </div>
        <p className="mt-4 flex items-center gap-2 font-mono text-xs text-muted-foreground">
          <Activity className="size-3.5" aria-hidden="true" />
          Every request carries a request ID you can search across logs, errors,
          and traces.
        </p>
      </div>
    </section>
  );
}
