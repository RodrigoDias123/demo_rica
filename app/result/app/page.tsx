import type { Metadata } from "next";
import Results from "@/components/Results";
import { getOptions } from "@/lib/options";

// Render on every request so OPTION_A and OPTION_B are read at run time,
// not frozen into the build.
export const dynamic = "force-dynamic";

export function generateMetadata(): Metadata {
  const { optionA, optionB } = getOptions();
  return { title: `${optionA} vs ${optionB} -- Result` };
}

// The page does not query the database. The Results component fetches
// /api/results from the browser, so this page loads even when the database
// is down.
export default function Page() {
  const { optionA, optionB } = getOptions();
  return <Results optionA={optionA} optionB={optionB} />;
}
