import Link from "next/link";
import { Logo } from "@/app/components/logo";

const columns: { title: string; links: { label: string; href: string }[] }[] = [
  {
    title: "Product",
    links: [
      { label: "Delivery", href: "#pipeline" },
      { label: "Signing", href: "#security" },
      { label: "Replay", href: "#lifecycle" },
      { label: "Pricing", href: "#" },
    ],
  },
  {
    title: "Developers",
    links: [
      { label: "Docs", href: "#integrate" },
      { label: "API reference", href: "#integrate" },
      { label: "Status", href: "#" },
      { label: "GitHub", href: "https://github.com/cove/cove" },
    ],
  },
  {
    title: "Company",
    links: [
      { label: "Blog", href: "#blog" },
      { label: "Contact", href: "#" },
    ],
  },
  {
    title: "Legal",
    links: [
      { label: "Privacy", href: "#" },
      { label: "Terms", href: "#" },
    ],
  },
];

export function Footer() {
  return (
    <footer className="border-t border-border bg-[#efe8d8] dark:bg-[#141211]">
      <div className="mx-auto max-w-[1152px] px-3 py-16">
        <div className="grid grid-cols-2 gap-10 md:grid-cols-4">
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
        <div className="mt-14 flex flex-col gap-4 border-t border-border pt-8 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-2.5">
            <Logo className="size-6" />
            <span className="text-sm text-muted-foreground">
              © 2026 Cove
            </span>
          </div>
          <p className="font-mono text-xs text-muted-foreground">
            Reliable webhook delivery · MIT licensed · API v1
          </p>
        </div>
      </div>
    </footer>
  );
}
