import Link from "next/link";
import { ArrowRight } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
import { CornerMarks } from "@/app/components/corner-marks";

export function CTA() {
  return (
    <section className="relative isolate border-b border-border py-24 md:py-32">
      <CornerMarks />
      <div
        aria-hidden="true"
        className="dot-field-edge pointer-events-none absolute inset-0"
      />
      <div className="relative mx-auto max-w-[672px] px-3 text-center">
        <p className="eyebrow">Start shipping</p>
        <h2 className="mt-4 text-[2.25rem] leading-[1.06] font-medium tracking-[-0.03em] text-balance md:text-[2.75rem]">
          Ship webhooks your customers can rely on.
        </h2>
        <p className="mt-5 text-base text-muted-foreground md:text-lg">
          Start with one endpoint. Keep the full delivery history.
        </p>
        <div className="mt-9 flex flex-wrap items-center justify-center gap-3">
          <Link
            href="#integrate"
            className={buttonVariants({ variant: "pill", size: "lg" })}
          >
            Get started
            <ArrowRight data-icon="inline-end" />
          </Link>
          <Link
            href="#integrate"
            className={buttonVariants({ variant: "outline-pill", size: "lg" })}
          >
            View the API
          </Link>
        </div>
      </div>
    </section>
  );
}
