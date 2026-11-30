import { cn } from "@cove/ui/lib/utils";
import { CornerMarks } from "@/app/components/corner-marks";

const stats = [
  { value: "8", label: "Retry attempts" },
  { value: "5s → 1h", label: "Backoff window" },
  { value: "256 KB", label: "Payload limit" },
  { value: "At-least-once", label: "Delivery guarantee" },
];

export function StatsStrip() {
  return (
    <section className="relative border-b border-dashed border-border bg-card/60">
      <CornerMarks />
      <div className="mx-auto grid max-w-[1280px] grid-cols-2 px-5 sm:px-8 lg:grid-cols-4 lg:px-14">
        {stats.map((stat, i) => (
          <div
            key={stat.label}
            className={cn(
              "px-2 py-10 text-center sm:px-6",
              i < 2 && "border-b border-dashed border-border lg:border-b-0",
              i % 2 === 1 && "border-l border-dashed border-border",
              i === 2 && "lg:border-l lg:border-dashed lg:border-border",
            )}
          >
            <p className="whitespace-nowrap font-heading text-[18px] leading-none tracking-tight sm:text-[28px] lg:text-[32px]">
              {stat.value}
            </p>
            <p className="eyebrow mt-3">{stat.label}</p>
          </div>
        ))}
      </div>
    </section>
  );
}
