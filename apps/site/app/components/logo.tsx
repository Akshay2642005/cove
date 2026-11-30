import { cn } from "@cove/ui/lib/utils";

export function Logo({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 32 32"
      fill="none"
      aria-hidden="true"
      className={cn("size-8", className)}
    >
      <rect
        x="0.5"
        y="0.5"
        width="31"
        height="31"
        rx="8.5"
        fill="var(--card)"
        stroke="var(--border)"
      />
      <path
        d="M12 8.5v9.5a5 5 0 0 0 10 0v-3"
        stroke="var(--primary)"
        strokeWidth="2.4"
        strokeLinecap="round"
      />
      <path
        d="M12 8.5h8"
        stroke="var(--primary)"
        strokeWidth="2.4"
        strokeLinecap="round"
      />
      <circle cx="22" cy="15" r="1.8" fill="var(--primary)" />
    </svg>
  );
}
