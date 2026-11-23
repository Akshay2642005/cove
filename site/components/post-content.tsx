import type { PostBlock } from "@/lib/posts";

export function PostContent({ blocks }: { blocks: PostBlock[] }) {
  return (
    <div className="prose-cove">
      {blocks.map((block, i) => {
        switch (block.type) {
          case "h2":
            return (
              <h2
                key={i}
                className="mt-12 mb-4 text-[1.5rem] leading-[1.2] font-medium tracking-[-0.02em] text-balance md:text-[1.75rem]"
              >
                {block.text}
              </h2>
            );
          case "h3":
            return (
              <h3
                key={i}
                className="mt-8 mb-3 text-base leading-snug font-medium text-foreground"
              >
                {block.text}
              </h3>
            );
          case "p":
            return (
              <p
                key={i}
                className="mt-5 text-base leading-[1.7] text-muted-foreground text-pretty"
              >
                {block.text}
              </p>
            );
          case "code":
            return (
              <pre
                key={i}
                className="mt-6 overflow-x-auto rounded-xl border border-border bg-[#0c0b0a] p-5 font-mono text-[13px] leading-[1.6] text-[#e8e2d4]"
              >
                <code>{block.text}</code>
              </pre>
            );
          case "ul":
            return (
              <ul key={i} className="mt-5 flex flex-col gap-2 pl-5">
                {block.items.map((item, j) => (
                  <li
                    key={j}
                    className="list-disc text-base leading-[1.7] text-muted-foreground text-pretty"
                  >
                    {item}
                  </li>
                ))}
              </ul>
            );
          case "quote":
            return (
              <blockquote
                key={i}
                className="mt-8 border-l-2 border-primary pl-5 text-base leading-[1.7] text-foreground italic"
              >
                {block.text}
              </blockquote>
            );
          default:
            return null;
        }
      })}
    </div>
  );
}
