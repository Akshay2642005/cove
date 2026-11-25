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



export function BlogRow() {
  return (
    <section id="blog" className="relative border-b border-dashed border-border scroll-mt-20">
      <CornerMarks />
      <div className="mx-auto max-w-[1280px] px-5 py-20 sm:px-8 md:py-28 lg:px-14">
        <p className="eyebrow">05 / journal</p>
        <h2 className="mt-5 max-w-[880px] font-heading text-[28px] leading-[1.05] font-normal tracking-tight text-balance md:text-[40px]">
          We publish the measurements.{" "}
          <span className="text-muted-foreground">
            Design notes and lessons from building the delivery path.
          </span>
        </h2>

        <div className="mt-12 grid gap-5 md:grid-cols-3">
          {posts.map((post) => (
            <Link key={post.slug} href={`/blog/${post.slug}`} className="group block h-full">
              <Card className="panel h-full gap-4 py-5 transition-colors group-hover:border-primary/40">
                <CardHeader className="gap-3">
                  <div className="flex items-center gap-3">
                    <Badge variant="mono">{post.tag}</Badge>
                    <span className="font-mono text-[11px] text-hr-dim">
                      {post.date}
                    </span>
                  </div>
                  <CardTitle className="font-heading text-[19px] leading-[1.15] font-normal group-hover:text-primary">
                    {post.title}
                  </CardTitle>
                  <CardDescription className="text-[13px] leading-relaxed">
                    {post.excerpt}
                  </CardDescription>
                </CardHeader>
                <CardContent className="mt-auto">
                  <span className="flex items-center gap-1 font-mono text-[11px] uppercase tracking-[0.12em] text-primary transition-transform group-hover:translate-x-0.5">
                    Read it
                    <ArrowUpRight className="size-3.5" aria-hidden="true" />
                  </span>
                </CardContent>
              </Card>
            </Link>
          ))}
        </div>

        <div className="mt-8">
          <Link
            href="/blog"
            className="inline-flex items-center gap-1 font-mono text-[11px] uppercase tracking-[0.12em] text-primary transition-transform hover:translate-x-0.5"
          >
            All posts
            <ArrowUpRight className="size-3.5" aria-hidden="true" />
          </Link>
        </div>
      </div>
    </section>
  );
}
