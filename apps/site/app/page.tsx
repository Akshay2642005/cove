import { BlogRow } from "@/app/components/blog-row";
import { CTA } from "@/app/components/cta";
import { CodeTabs } from "@/app/components/code-tabs";
import { Features } from "@/app/components/features";
import { Hero } from "@/app/components/hero";
import { Lifecycle } from "@/app/components/lifecycle";
import { Pipeline } from "@/app/components/pipeline";
import { StatsStrip } from "@/app/components/stats-strip";

export default function Page() {
  return (
    <>
      <Hero />
      <StatsStrip />
      <Lifecycle />
      <Pipeline />
      <Features />
      <CodeTabs />
      <BlogRow />
      <CTA />
    </>
  );
}
