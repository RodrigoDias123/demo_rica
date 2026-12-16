import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import RootLayout from "@/app/layout";

describe("RootLayout", () => {
  it("wraps the page in an English html document", () => {
    const html = renderToStaticMarkup(
      <RootLayout>
        <p>page content</p>
      </RootLayout>,
    );

    expect(html).toMatch(/^<html lang="en">/);
    expect(html).toContain("<body><p>page content</p></body>");
  });
});
