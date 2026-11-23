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
    <section id="lifecycle" className="relative scroll-mt-20 border-b border-border">
      <CornerMarks />
      <div className="mx-auto max-w-[1152px] px-3 py-16 md:py-24">
        <p className="eyebrow">Delivery lifecycle</p>
        <h2 className="mt-4 max-w-[820px] text-[1.75rem] leading-[1.15] font-medium tracking-[-0.025em] text-balance md:text-[2.25rem] md:leading-[1.1] md:tracking-[-0.03em]">
          Every delivery, accounted for.{" "}
          <span className="text-muted-foreground">
            One clear state for every attempt — nothing disappears into a queue.
          </span>
        </h2>

      <div className="mt-12">
        <Accordion defaultValue={["01"]} className="border-t border-border">
          {states.map((state) => (
            <AccordionItem key={state.id} value={state.id}>
              <AccordionTrigger className="py-4">
                <span className="flex items-baseline gap-3">
                  <span className="font-mono text-xs text-muted-foreground">
                    {state.id}/
                  </span>
                  <span className={`font-mono text-sm font-medium ${state.tone}`}>
                    {state.name}
                  </span>
                </span>
              </AccordionTrigger>
              <AccordionContent className="max-w-[640px] text-[15px] leading-relaxed text-muted-foreground">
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
