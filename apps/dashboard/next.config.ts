import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  transpilePackages: ["@cove/ui", "@cove/api-client"],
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
