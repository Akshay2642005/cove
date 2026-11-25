import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { CornerMarks } from "@/app/components/corner-marks";
import { PostContent } from "@/components/post-content";
import { getPost, posts } from "@/lib/posts";

export function generateStaticParams() {
  return posts.map((post) => ({ slug: post.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const post = getPost(slug);
  if (!post) return {};
  return {
    title: `${post.title} — Cove`,
    description: post.excerpt,
  };
}

export default async function PostPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const post = getPost(slug);

  if (!post) {
    return (
      <section className="relative border-b border-dashed border-border scroll-mt-20">
        <CornerMarks />
        <div className="mx-auto max-w-[1280px] px-5 py-20 sm:px-8 md:py-28 lg:px-14">
          <p className="text-[15px] text-muted-foreground">Post not found.</p>
          <Link
            href="/blog"
            className="mt-4 inline-flex items-center gap-1 font-mono text-xs uppercase tracking-[0.12em] text-primary"
          >
            <ArrowLeft className="size-3.5" aria-hidden="true" />
            Back to blog
          </Link>
        </div>
      </section>
    );
  }

  return (
    <article className="relative border-b border-dashed border-border scroll-mt-20">
      <CornerMarks />
      <div className="mx-auto max-w-[1280px] px-5 py-20 sm:px-8 md:py-28 lg:px-14">
        <div className="max-w-[760px]">
        <Link
          href="/blog"
          className="inline-flex items-center gap-1 font-mono text-[11px] uppercase tracking-[0.12em] text-muted-foreground transition-colors hover:text-foreground"
        >
          <ArrowLeft className="size-3.5" aria-hidden="true" />
          All posts
        </Link>

        <div className="mt-10 flex flex-wrap items-center gap-3">
          <span className="font-mono text-[11px] uppercase tracking-[0.12em] text-primary">{post.tag}</span>
          <span className="font-mono text-[11px] text-hr-dim">{post.date}</span>
          <span className="font-mono text-[11px] text-hr-dim">
            {post.readingTime}
          </span>
        </div>

        <h1 className="mt-4 font-heading text-[28px] leading-[1.05] font-normal tracking-tight text-balance md:text-[40px]">
          {post.title}
        </h1>

        <p className="mt-6 text-[15px] leading-[1.75] text-muted-foreground text-pretty">
          {post.excerpt}
        </p>

        <PostContent blocks={post.blocks} />
        </div>
      </div>
    </article>
  );
}
