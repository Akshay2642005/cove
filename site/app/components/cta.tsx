import Link from "next/link";
import { ArrowRight } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
import { CornerMarks } from "@/app/components/corner-marks";

export function CTA() {
  return (
    <section className="relative isolate border-b border-dashed border-border py-28 md:py-36">
      <CornerMarks top bottom />
      <div
        aria-hidden="true"
        className="dot-field-edge pointer-events-none absolute inset-0"
      />
      <div className="relative mx-auto max-w-[720px] px-5 text-center sm:px-8">
        <p className="kicker justify-center">Start shipping</p>
        <h2 className="mt-6 font-heading text-[30px] leading-[1.02] font-normal tracking-tight text-balance md:text-[44px]">
          Ship webhooks your customers can rely on.
        </h2>
        <p className="mx-auto mt-6 max-w-[46ch] text-[15px] leading-[1.75] text-muted-foreground">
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
