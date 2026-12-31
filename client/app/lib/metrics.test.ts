import { describe, it, expect } from "vitest";

import { METRIC_ORDER, parseMetrics, toggleMetric } from "./metrics";
import type { MetricKey } from "./metrics";

describe("METRIC_ORDER", () => {
  it("elements are unique", () => {
    expect(new Set(METRIC_ORDER).size).toBe(METRIC_ORDER.length);
  });
});

describe("parseMetrics", () => {
  it.each<[string[], MetricKey[]]>([
    [[], []],
    [
      ["co2", "bogus", "co2", "temp", "rh"],
      ["co2", "temp", "rh"],
    ],
  ])("parses %j", (input, want) => {
    expect(parseMetrics(input)).toEqual(want);
  });
});

describe("toggleMetric", () => {
  it.each<[MetricKey[], MetricKey, MetricKey[]]>([
    [["temp"], "temp", ["temp"]],
    [["temp"], "co2", ["temp", "co2"]],
    [["temp", "co2"], "temp", ["co2"]],
    [["temp", "co2"], "rh", ["temp", "rh"]],
  ])("toggles %j with %s", (selected, metric, want) => {
    expect(toggleMetric(selected, metric)).toEqual(want);
  });
});
