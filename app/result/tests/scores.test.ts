import { describe, expect, it } from "vitest";
import { collectVotes, formatVoteCount, getPercentages } from "@/lib/scores";

describe("collectVotes", () => {
  it("returns zeros for no rows", () => {
    expect(collectVotes([])).toEqual({ a: 0, b: 0 });
  });

  it("reads counts returned as strings by pg", () => {
    expect(
      collectVotes([
        { vote: "a", count: "3" },
        { vote: "b", count: "2" },
      ]),
    ).toEqual({ a: 3, b: 2 });
  });

  it("fills in a missing option with zero", () => {
    expect(collectVotes([{ vote: "b", count: 7 }])).toEqual({ a: 0, b: 7 });
  });

  it("ignores votes other than a and b", () => {
    expect(
      collectVotes([
        { vote: "a", count: "1" },
        { vote: "c", count: "9" },
      ]),
    ).toEqual({ a: 1, b: 0 });
  });
});

describe("getPercentages", () => {
  it("is 50/50 when there are no votes", () => {
    expect(getPercentages(0, 0)).toEqual({ a: 50, b: 50 });
  });

  it("is 100/0 with votes for one option only", () => {
    expect(getPercentages(4, 0)).toEqual({ a: 100, b: 0 });
    expect(getPercentages(0, 4)).toEqual({ a: 0, b: 100 });
  });

  it("rounds a and gives b the rest so the sum is 100", () => {
    expect(getPercentages(1, 2)).toEqual({ a: 33, b: 67 });
    expect(getPercentages(2, 1)).toEqual({ a: 67, b: 33 });
    expect(getPercentages(1, 1)).toEqual({ a: 50, b: 50 });
  });
});

describe("formatVoteCount", () => {
  it("uses the right wording for 0, 1 and many votes", () => {
    expect(formatVoteCount(0)).toBe("No votes yet");
    expect(formatVoteCount(1)).toBe("1 vote");
    expect(formatVoteCount(2)).toBe("2 votes");
    expect(formatVoteCount(1500)).toBe("1500 votes");
  });
});
