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
      <section className="relative border-b border-border scroll-mt-20">
        <CornerMarks />
        <div className="mx-auto max-w-[1152px] px-3 py-16 md:py-24">
          <p className="text-base text-muted-foreground">Post not found.</p>
          <Link
            href="/blog"
            className="mt-4 inline-flex items-center gap-1 font-mono text-xs text-primary"
          >
            <ArrowLeft className="size-3.5" aria-hidden="true" />
            Back to blog
          </Link>
        </div>
      </section>
    );
  }

  return (
    <article className="relative border-b border-border scroll-mt-20">
      <CornerMarks />
      <div className="mx-auto max-w-[760px] px-3 py-16 md:py-24">
        <Link
          href="/blog"
          className="inline-flex items-center gap-1 font-mono text-xs text-muted-foreground transition-colors hover:text-foreground"
        >
          <ArrowLeft className="size-3.5" aria-hidden="true" />
          All posts
        </Link>

        <div className="mt-8 flex items-center gap-3">
          <span className="font-mono text-xs text-primary">{post.tag}</span>
          <span className="font-mono text-xs text-hr-dim">{post.date}</span>
          <span className="font-mono text-xs text-hr-dim">
            {post.readingTime}
          </span>
        </div>

        <h1 className="mt-4 text-[1.75rem] leading-[1.15] font-medium tracking-[-0.025em] text-balance md:text-[2.25rem] md:leading-[1.1] md:tracking-[-0.03em]">
          {post.title}
        </h1>

        <p className="mt-5 text-base leading-[1.7] text-muted-foreground text-pretty">
          {post.excerpt}
        </p>

        <PostContent blocks={post.blocks} />
      </div>
    </article>
  );
}
