import Link from "next/link";
import { ArrowUpRight } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { CornerMarks } from "@/app/components/corner-marks";

const posts = [
  {
    tag: "Architecture",
    date: "Nov 2026",
    title: "Designing a transactional outbox",
    excerpt:
      "Why the database is the source of truth, Redis is only the transport, and a committed event can never be lost to a broker outage.",
  },
  {
    tag: "Reliability",
    date: "Nov 2026",
    title: "Retry policies that don't melt your endpoint",
    excerpt:
      "Eight attempts, 5s → 1h, and jitter — how the backoff curve is chosen, and where queue retries and delivery retries stop overlapping.",
  },
  {
    tag: "Security",
    date: "Nov 2026",
    title: "Validating destination URLs against SSRF",
    excerpt:
      "Scheme checks, DNS resolution, connection targets, redirects off — what it takes to safely fetch a URL a user gave you.",
  },
];

export function BlogRow() {
  return (
    <section id="blog" className="relative border-b border-border scroll-mt-20">
      <CornerMarks />
      <div className="mx-auto max-w-[1152px] px-3 py-16 md:py-24">
        <p className="eyebrow">From the engineering log</p>
        <h2 className="mt-4 max-w-[820px] text-[1.75rem] leading-[1.15] font-medium tracking-[-0.025em] text-balance md:text-[2.25rem] md:leading-[1.1] md:tracking-[-0.03em]">
          We publish the measurements.{" "}
          <span className="text-muted-foreground">
            Design notes and lessons from building the delivery path.
          </span>
        </h2>

        <div className="mt-12 grid gap-6 md:grid-cols-3">
          {posts.map((post) => (
            <Link key={post.title} href="#" className="group block h-full">
              <Card className="h-full bg-card transition-colors group-hover:border-primary/40">
                <CardHeader className="gap-3">
                  <div className="flex items-center gap-3">
                    <Badge variant="mono">{post.tag}</Badge>
                    <span className="font-mono text-xs text-hr-dim">
                      {post.date}
                    </span>
                  </div>
                  <CardTitle className="text-base leading-snug font-medium">
                    {post.title}
                  </CardTitle>
                  <CardDescription className="text-sm leading-relaxed">
                    {post.excerpt}
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <span className="flex items-center gap-1 font-mono text-xs text-primary transition-transform group-hover:translate-x-0.5">
                    Read it
                    <ArrowUpRight className="size-3.5" aria-hidden="true" />
                  </span>
                </CardContent>
              </Card>
            </Link>
          ))}
        </div>
      </div>
    </section>
  );
}
