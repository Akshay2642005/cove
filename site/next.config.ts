import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  /* Static export: the landing page is a pure static site.
     cacheComponents / partialPrefetching enable PPR, which cannot run in
     export mode, so they stay off. */
  output: "export",
  experimental: {
    agentFeedback: true,
  },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
