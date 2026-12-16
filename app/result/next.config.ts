import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Build a self-contained server in .next/standalone (see README).
  output: "standalone",
  // Do not let `next dev` write an AGENTS.md file into this folder.
  agentRules: false,
};

export default nextConfig;
