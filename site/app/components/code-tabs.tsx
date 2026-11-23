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
      className="relative scroll-mt-20 border-b border-border py-16 md:py-24"
    >
      <CornerMarks />
      <div className="mx-auto max-w-[1152px] px-3 md:px-4">
        <h2 className="max-w-4xl font-medium text-balance text-[1.75rem] leading-[1.15] tracking-[-0.025em] md:text-[2.25rem] md:leading-[1.1] md:tracking-[-0.03em]">
          <span className="text-foreground">Three steps to your first delivery.</span>{" "}
          <span className="text-muted-foreground">
            Publish an event, verify the signature, replay when you need to.
          </span>
        </h2>

        <div className="mt-12 flex flex-col gap-6">
          <p className="text-base leading-relaxed text-muted-foreground text-pretty">
            The API, the SDKs, and the webhook receiver all speak the same four
            verbs. Pick a language — the rest is copy-paste.
          </p>
          <dl className="grid grid-cols-1 gap-6 sm:grid-cols-3">
            {verbs.map((item) => (
              <div
                key={item.verb}
                className="flex flex-col gap-1 border-t border-border pt-4"
              >
                <dt className="font-mono text-sm font-medium text-primary">
                  {item.verb}
                </dt>
                <dd className="text-sm leading-relaxed text-muted-foreground">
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
