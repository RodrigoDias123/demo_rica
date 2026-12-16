// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import Page, { dynamic, generateMetadata } from "@/app/page";
import { stubFetch } from "./helpers";

beforeEach(() => {
  // The page itself never queries the database; the browser polls the API.
  stubFetch().mockReturnValue(new Promise(() => {}));
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
});

describe("page /", () => {
  it("is rendered on every request", () => {
    expect(dynamic).toBe("force-dynamic");
  });

  it("shows the option names from the environment", () => {
    vi.stubEnv("OPTION_A", "Tabs");
    vi.stubEnv("OPTION_B", "Spaces");

    render(Page());

    expect(screen.getByText("Tabs")).toBeInTheDocument();
    expect(screen.getByText("Spaces")).toBeInTheDocument();
    expect(generateMetadata()).toEqual({ title: "Tabs vs Spaces -- Result" });
  });

  it("falls back to Cats and Dogs", () => {
    vi.stubEnv("OPTION_A", undefined);
    vi.stubEnv("OPTION_B", undefined);

    render(Page());

    expect(screen.getByText("Cats")).toBeInTheDocument();
    expect(screen.getByText("Dogs")).toBeInTheDocument();
  });
});
