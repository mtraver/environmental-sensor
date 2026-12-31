export const METRIC_ORDER = [
  "temp",
  "rh",
  "aqi",
  "co2",
  "vocIndex",
  "noxIndex",
  "hcho",
  "pm1",
  "pm25",
  "pm4",
  "pm10",
] as const satisfies readonly string[];
export type MetricKey = (typeof METRIC_ORDER)[number];

export const DEFAULT_METRIC: MetricKey = "temp";

export const MAX_METRICS = 2;

function isMetricKey(s: string): s is MetricKey {
  return (METRIC_ORDER as readonly string[]).includes(s);
}

export function parseMetrics(values: string[]): MetricKey[] {
  return [...new Set(values.filter(isMetricKey))];
}

// toggleMetric deselects a selected metric, unless it's the only one. Otherwise
// it keeps the first metric and makes the new one the second.
export function toggleMetric(
  selected: MetricKey[],
  metric: MetricKey,
): MetricKey[] {
  if (selected.includes(metric)) {
    return selected.length === 1
      ? selected
      : selected.filter((m) => m !== metric);
  }
  return [selected[0], metric];
}

type CellRenderer = "number" | "aqiBadge";

type AxisDomainFn = (
  domain: readonly [number, number],
  allowDataOverflow: boolean,
) => readonly [number, number];

type YDomain = readonly [number, number] | AxisDomainFn;

export interface MetricConfig {
  label: string;
  shortLabel: string;
  unit: string;
  decimals: number;
  yDomain: YDomain;
  // Optional custom cell renderer for the latest readings table.
  // If omitted, falls back to a plain number.
  cellRenderer?: CellRenderer;
}

function pmYDomain(
  domain: readonly [number, number],
): readonly [number, number] {
  const [min, max] = domain;
  return [Math.floor(min * 0.9), Math.ceil(max * 1.1)];
}

export const METRICS: Record<MetricKey, MetricConfig> = {
  temp: {
    label: "Temperature",
    shortLabel: "Temp",
    unit: "°C",
    decimals: 2,
    yDomain: ([min, max]) => [
      Math.floor(min * 2) / 2 - 0.5,
      Math.ceil(max * 2) / 2 + 0.5,
    ],
  },
  rh: {
    label: "Relative Humidity",
    shortLabel: "RH",
    unit: "%",
    decimals: 2,
    yDomain: ([min, max]) => [
      Math.max(0, Math.floor(min * 2) / 2 - 1),
      Math.min(100, Math.ceil(max * 2) / 2 + 1),
    ],
  },
  pm1: {
    label: "PM1.0",
    shortLabel: "PM1.0",
    unit: "µg/m³",
    decimals: 2,
    yDomain: pmYDomain,
  },
  pm25: {
    label: "PM2.5",
    shortLabel: "PM2.5",
    unit: "µg/m³",
    decimals: 2,
    yDomain: pmYDomain,
  },
  pm4: {
    label: "PM4",
    shortLabel: "PM4",
    unit: "µg/m³",
    decimals: 2,
    yDomain: pmYDomain,
  },
  pm10: {
    label: "PM10",
    shortLabel: "PM10",
    unit: "µg/m³",
    decimals: 2,
    yDomain: pmYDomain,
  },
  aqi: {
    label: "AQI",
    shortLabel: "AQI",
    unit: "",
    decimals: 0,
    yDomain: ([min, max]) => {
      const low = Math.max(0, Math.floor(min * 0.9));
      const high = Math.ceil(max * 1.1);

      // Ensure at least an 8-point span so the axis isn't super tight.
      const mid = (low + high) / 2;
      return high - low < 8
        ? [Math.max(0, Math.floor(mid - 4)), Math.ceil(mid + 4)]
        : [low, high];
    },
    cellRenderer: "aqiBadge",
  },
  co2: {
    label: "CO₂",
    shortLabel: "CO₂",
    unit: "ppm",
    decimals: 0,
    yDomain: ([min, max]) => [
      Math.floor(min * 2) / 2 - 1,
      Math.ceil(max * 2) / 2 + 1,
    ],
  },
  vocIndex: {
    label: "VOC Index",
    shortLabel: "VOC",
    unit: "",
    decimals: 2,
    yDomain: ([min, max]) => [
      Math.floor(min * 2) / 2 - 0.5,
      Math.ceil(max * 2) / 2 + 0.5,
    ],
  },
  noxIndex: {
    label: "NOₓ Index",
    shortLabel: "NOₓ",
    unit: "",
    decimals: 2,
    yDomain: ([min, max]) => [
      Math.floor(min * 2) / 2 - 0.5,
      Math.ceil(max * 2) / 2 + 0.5,
    ],
  },
  hcho: {
    label: "Formaldehyde (HCHO)",
    shortLabel: "HCHO",
    unit: "ppb",
    decimals: 2,
    yDomain: ([min, max]) => [
      Math.floor(min * 2) / 2 - 0.5,
      Math.ceil(max * 2) / 2 + 0.5,
    ],
  },
};
