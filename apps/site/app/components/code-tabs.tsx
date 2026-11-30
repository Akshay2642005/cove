import { CornerMarks } from "@/app/components/corner-marks";

const verbs = [
  {
    verb: "publish",
    description: "Accept an event with one POST and an Idempotency-Key.",
  },
  {
    verb: "verify",
    description: "Check X-Cove-Signature over the raw body in your handler.",
  },
  {
    verb: "replay",
    description: "Re-send any failed delivery from its attempt history.",
  },
];

export function CodeTabs() {
  return (
    <section
      id="integrate"
      className="relative scroll-mt-20 border-b border-dashed border-border py-20 md:py-28"
    >
      <CornerMarks />
      <div className="mx-auto max-w-[1280px] px-5 sm:px-8 lg:px-14">
        <p className="eyebrow">04 / integrate</p>
        <h2 className="mt-5 max-w-[880px] font-heading text-[28px] leading-[1.05] font-normal tracking-tight text-balance md:text-[40px]">
          <span className="text-foreground">Three steps to your first delivery.</span>{" "}
          <span className="text-muted-foreground">
            Publish, verify, replay.
          </span>
        </h2>

        <div className="mt-12 flex flex-col gap-8">
          <p className="max-w-[560px] text-[15px] leading-[1.75] text-muted-foreground text-pretty">
            The API, the SDKs, and the webhook receiver all speak the same four
            verbs. Pick a language — the rest is copy-paste.
          </p>
          <dl className="grid grid-cols-1 gap-6 sm:grid-cols-3">
            {verbs.map((item, i) => (
              <div
                key={item.verb}
                className="flex flex-col gap-2 border-t border-dashed border-border pt-4"
              >
                <span className="font-mono text-[11px] tracking-[0.16em] text-muted-foreground">
                  {String(i + 1).padStart(2, "0")}
                </span>
                <dt className="font-mono text-[13px] font-medium uppercase tracking-[0.08em] text-primary">
                  {item.verb}
                </dt>
                <dd className="text-[13px] leading-relaxed text-muted-foreground">
                  {item.description}
                </dd>
              </div>
            ))}
          </dl>
        </div>
      </div>
    </section>
  );
}
