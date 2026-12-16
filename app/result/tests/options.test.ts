import { describe, expect, it } from "vitest";
import { getOptions } from "@/lib/options";

describe("getOptions", () => {
  it("defaults to Cats and Dogs", () => {
    expect(getOptions({})).toEqual({ optionA: "Cats", optionB: "Dogs" });
  });

  it("treats empty values as unset", () => {
    expect(getOptions({ OPTION_A: "", OPTION_B: "" })).toEqual({
      optionA: "Cats",
      optionB: "Dogs",
    });
  });

  it("reads OPTION_A and OPTION_B", () => {
    expect(getOptions({ OPTION_A: "Tabs", OPTION_B: "Spaces" })).toEqual({
      optionA: "Tabs",
      optionB: "Spaces",
    });
  });
});
