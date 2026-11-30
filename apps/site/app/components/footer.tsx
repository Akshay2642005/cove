import Link from "next/link";
import { Logo } from "@/app/components/logo";

const columns: { title: string; links: { label: string; href: string }[] }[] = [
  {
    title: "Product",
    links: [
      { label: "Delivery", href: "#pipeline" },
      { label: "Signing", href: "#security" },
      { label: "Replay", href: "#lifecycle" },
    ],
  },
  {
    title: "Developers",
    links: [
      { label: "Docs", href: "#integrate" },
      { label: "API reference", href: "#integrate" },
      { label: "GitHub", href: "https://github.com/Akshay2642005/cove" },
    ],
  },
  {
    title: "Project",
    links: [
      { label: "Blog", href: "/blog" },
      {
        label: "Contributing",
        href: "https://github.com/Akshay2642005/cove/blob/main/CONTRIBUTING.md",
      },
      {
        label: "Changelog",
        href: "https://github.com/Akshay2642005/cove/releases",
      },
      {
        label: "License",
        href: "https://github.com/Akshay2642005/cove/blob/main/LICENSE",
      },
    ],
  },
];

export function Footer() {
  return (
    <footer className="border-t border-dashed border-border bg-[#efe8d8] dark:bg-[#141211]">
      <div className="mx-auto w-full max-w-[1280px] px-5 sm:px-8 lg:px-14">
        <div className="grid grid-cols-2 gap-10 py-16 md:grid-cols-[1.4fr_repeat(3,1fr)]">
          <div className="col-span-2 flex flex-col gap-4 md:col-span-1">
            <Link href="/" className="flex w-fit items-center gap-2.5">
              <Logo className="size-7" />
              <span className="font-heading text-[15px] leading-none tracking-tight">
                Cove
              </span>
            </Link>
            <p className="max-w-[26ch] text-sm leading-relaxed text-muted-foreground">
              Webhook delivery infrastructure for teams that need every event to
              arrive.
            </p>
            <p className="font-mono text-xs text-muted-foreground">
              Open source · MIT licensed · API v1
            </p>
          </div>
          {columns.map((column) => (
            <div key={column.title} className="flex flex-col gap-3">
              <p className="eyebrow">{column.title}</p>
              {column.links.map((link) => (
                <Link
                  key={link.label}
                  href={link.href}
                  className="w-fit text-sm text-muted-foreground transition-colors hover:text-foreground"
                >
                  {link.label}
                </Link>
              ))}
            </div>
          ))}
        </div>
        <div className="flex flex-col gap-4 border-t border-dashed border-border py-6 sm:flex-row sm:items-center sm:justify-between">
          <span className="text-xs text-muted-foreground">
            © 2026 Cove contributors
          </span>
          <span className="font-mono text-xs text-muted-foreground">
            Events in. Delivered.
          </span>
        </div>
      </div>
      <div aria-hidden="true" className="overflow-hidden">
        <p className="wordmark mx-auto max-w-[1280px] translate-y-[0.1em] whitespace-nowrap px-4 text-[clamp(88px,25vw,360px)]">
          COVE
        </p>
      </div>
    </footer>
  );
}
