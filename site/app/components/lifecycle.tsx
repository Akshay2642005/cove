"use client";

import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion";
import { CornerMarks } from "@/app/components/corner-marks";

const states = [
  {
    id: "01",
    name: "pending",
    tone: "text-muted-foreground",
    description:
      "The event and one delivery record per matching endpoint were committed in a single database transaction. The outbox message exists — nothing is in flight yet.",
  },
  {
    id: "02",
    name: "processing",
    tone: "text-hr-amber",
    description:
      "A worker picked the delivery up from the queue. It validates the destination URL, resolves DNS, signs the raw body, and fires the HTTP request.",
  },
  {
    id: "03",
    name: "delivered",
    tone: "text-hr-green",
    description:
      "Your endpoint answered 2xx and the signature round-trip is done. The attempt is recorded with timing and response details forever.",
  },
  {
    id: "04",
    name: "retry_scheduled",
    tone: "text-hr-amber",
    description:
      "A non-2xx, timeout, or connection error moved the delivery back to the queue with exponential backoff and jitter — up to 8 attempts, 5s → 1h.",
  },
  {
    id: "05",
    name: "failed",
    tone: "text-hr-red",
    description:
      "The attempt budget is spent, or the endpoint is gone. Nothing is lost: the full attempt history stays, and one POST to the replay endpoint re-queues it.",
  },
];

export function Lifecycle() {
  return (
    <section id="lifecycle" className="relative scroll-mt-20 border-b border-dashed border-border">
      <CornerMarks />
      <div className="mx-auto max-w-[1280px] px-5 py-20 sm:px-8 md:py-28 lg:px-14">
        <div className="grid gap-12 lg:grid-cols-[minmax(0,0.8fr)_minmax(0,1.2fr)] lg:gap-16">
          <div>
            <p className="eyebrow">01 / lifecycle</p>
            <h2 className="mt-5 font-heading text-[28px] leading-[1.05] font-normal tracking-tight text-balance md:text-[40px]">
              Every delivery, accounted for.{" "}
              <span className="text-muted-foreground">
                One clear state for every attempt.
              </span>
            </h2>
            <p className="mt-6 max-w-[36ch] text-[15px] leading-[1.75] text-muted-foreground">
              Nothing disappears into a queue. Each attempt carries a state you
              can query, trace, and replay.
            </p>
          </div>

          <Accordion
            defaultValue={["01"]}
            className="border-t border-dashed border-border"
          >
            {states.map((state) => (
              <AccordionItem
                key={state.id}
                value={state.id}
                className="border-dashed"
              >
                <AccordionTrigger className="py-5">
                  <span className="flex items-baseline gap-3">
                    <span className="font-mono text-xs text-muted-foreground">
                      {state.id}/
                    </span>
                    <span
                      className={`font-mono text-[15px] font-medium ${state.tone}`}
                    >
                      {state.name}
                    </span>
                  </span>
                </AccordionTrigger>
                <AccordionContent className="max-w-[640px] pb-5 text-[14px] leading-[1.75] text-muted-foreground">
                  {state.description}
                </AccordionContent>
              </AccordionItem>
            ))}
          </Accordion>
        </div>
      </div>
    </section>
  );
}
