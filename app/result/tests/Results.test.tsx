// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import Results, { POLL_INTERVAL_MS } from "@/components/Results";
import { jsonResponse, stubFetch } from "./helpers";

let fetchMock: ReturnType<typeof stubFetch>;

// Let pending promises (fetch, res.json) settle and advance the poll timer.
async function advance(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
  });
}

beforeEach(() => {
  vi.useFakeTimers();
  fetchMock = stubFetch();
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe("Results", () => {
  it("shows the option names, 50/50 and no votes before the first answer", () => {
    fetchMock.mockReturnValue(new Promise(() => {}));
    render(<Results optionA="Cats" optionB="Dogs" />);

    expect(screen.getByText("Cats")).toBeInTheDocument();
    expect(screen.getByText("Dogs")).toBeInTheDocument();
    expect(screen.getByTestId("percent-a")).toHaveTextContent("50.0%");
    expect(screen.getByTestId("percent-b")).toHaveTextContent("50.0%");
    expect(screen.getByText("No votes yet")).toBeInTheDocument();
  });

  it("renders percentages, background widths and the vote count", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ a: 3, b: 1, total: 4 }));
    const { container } = render(<Results optionA="Cats" optionB="Dogs" />);
    await advance(0);

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/results",
      expect.objectContaining({ cache: "no-store" }),
    );
    expect(screen.getByTestId("percent-a")).toHaveTextContent("75.0%");
    expect(screen.getByTestId("percent-b")).toHaveTextContent("25.0%");
    expect(screen.getByText("4 votes")).toBeInTheDocument();
    expect(container.querySelector("#background-stats-1")).toHaveStyle({
      width: "75%",
    });
    expect(container.querySelector("#background-stats-2")).toHaveStyle({
      width: "25%",
    });
  });

  it("uses the singular for one vote", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ a: 0, b: 1, total: 1 }));
    render(<Results optionA="Cats" optionB="Dogs" />);
    await advance(0);

    expect(screen.getByText("1 vote")).toBeInTheDocument();
  });

  it("polls every second", async () => {
    fetchMock
      .mockResolvedValueOnce(jsonResponse({ a: 1, b: 1, total: 2 }))
      .mockResolvedValueOnce(jsonResponse({ a: 2, b: 1, total: 3 }));
    render(<Results optionA="Cats" optionB="Dogs" />);
    await advance(0);
    expect(screen.getByText("2 votes")).toBeInTheDocument();

    await advance(POLL_INTERVAL_MS);

    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(screen.getByText("3 votes")).toBeInTheDocument();
  });

  it("keeps the last values and shows a note while the API returns 503", async () => {
    fetchMock
      .mockResolvedValueOnce(jsonResponse({ a: 1, b: 3, total: 4 }))
      .mockResolvedValueOnce(jsonResponse({ detail: "database unavailable" }, 503))
      .mockResolvedValueOnce(jsonResponse({ a: 1, b: 4, total: 5 }));
    render(<Results optionA="Cats" optionB="Dogs" />);
    await advance(0);
    expect(screen.queryByRole("status")).not.toBeInTheDocument();

    await advance(POLL_INTERVAL_MS);

    expect(screen.getByRole("status")).toHaveTextContent("Waiting for the database");
    expect(screen.getByTestId("percent-a")).toHaveTextContent("25.0%");
    expect(screen.getByText("4 votes")).toBeInTheDocument();

    await advance(POLL_INTERVAL_MS);

    expect(screen.queryByRole("status")).not.toBeInTheDocument();
    expect(screen.getByText("5 votes")).toBeInTheDocument();
  });

  it("keeps the last values on a network error", async () => {
    fetchMock
      .mockResolvedValueOnce(jsonResponse({ a: 2, b: 2, total: 4 }))
      .mockRejectedValueOnce(new TypeError("Failed to fetch"));
    render(<Results optionA="Cats" optionB="Dogs" />);
    await advance(0);
    await advance(POLL_INTERVAL_MS);

    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(screen.getByText("4 votes")).toBeInTheDocument();
    expect(screen.queryByRole("status")).not.toBeInTheDocument();
  });

  it("stops polling after unmount", async () => {
    fetchMock.mockImplementation(async () => jsonResponse({ a: 1, b: 0, total: 1 }));
    const { unmount } = render(<Results optionA="Cats" optionB="Dogs" />);
    await advance(0);
    expect(fetchMock).toHaveBeenCalledTimes(1);

    unmount();
    await advance(POLL_INTERVAL_MS * 5);

    expect(fetchMock).toHaveBeenCalledTimes(1);
  });
});
