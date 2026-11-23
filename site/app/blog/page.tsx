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
import { posts } from "@/lib/posts";

export const metadata = {
  title: "Blog — Cove",
  description:
    "Design notes and lessons from building the Cove webhook delivery path.",
};

export default function BlogIndexPage() {
  return (
    <section className="relative border-b border-border scroll-mt-20">
      <CornerMarks />
      <div className="mx-auto max-w-[1152px] px-3 py-16 md:py-24">
        <p className="eyebrow">From the engineering log</p>
        <h1 className="mt-4 max-w-[820px] text-[1.75rem] leading-[1.15] font-medium tracking-[-0.025em] text-balance md:text-[2.25rem] md:leading-[1.1] md:tracking-[-0.03em]">
          We publish the measurements.{" "}
          <span className="text-muted-foreground">
            Design notes and lessons from building the delivery path.
          </span>
        </h1>

        <div className="mt-12 grid gap-6 md:grid-cols-2 lg:grid-cols-3">
          {posts.map((post) => (
            <Link
              key={post.slug}
              href={`/blog/${post.slug}`}
              className="group block h-full"
            >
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
                <CardContent className="flex items-center justify-between">
                  <span className="font-mono text-xs text-muted-foreground">
                    {post.readingTime}
                  </span>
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
