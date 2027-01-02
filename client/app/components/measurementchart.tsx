import type { JSX } from "react";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useSearchParams } from "react-router";
import {
  Button,
  Center,
  Checkbox,
  Group,
  Loader,
  Stack,
  Text,
  useMantineTheme,
} from "@mantine/core";
import { ChartTooltip, LineChart } from "@mantine/charts";
import { useMediaQuery } from "@mantine/hooks";
import fnv1a from "@sindresorhus/fnv1a";
import type { TooltipPayloadEntry } from "recharts";
import type { Measurement } from "../types/__generated__/graphql";
import {
  DEFAULT_METRIC,
  MAX_METRICS,
  METRICS,
  METRIC_ORDER,
  parseMetrics,
  toggleMetric,
} from "../lib/metrics";
import type { MetricKey } from "../lib/metrics";
import { formatDate } from "../lib/time";
import "@mantine/charts/styles.css";
import classes from "../css/measurementchart.module.css";

type SeriesPoint = {
  timestamp: number;
  value: number;
};

type DeviceSeries = Record<MetricKey, SeriesPoint[]>;

type ChartDataByDevice = Record<string, DeviceSeries>;

function emptyDeviceSeries(): DeviceSeries {
  return METRIC_ORDER.reduce((accumulator, k) => {
    accumulator[k] = [];
    return accumulator;
  }, {} as DeviceSeries);
}

function normalizeMeasurements(measurements: Measurement[]): ChartDataByDevice {
  const result: ChartDataByDevice = {};

  for (const m of measurements) {
    const ts = new Date(m.timestamp).getTime();
    if (Number.isNaN(ts)) continue;

    if (!result[m.deviceId]) {
      result[m.deviceId] = emptyDeviceSeries();
    }

    for (const key of METRIC_ORDER) {
      const value = m[key];
      if (value != null) {
        result[m.deviceId][key].push({ timestamp: ts, value });
      }
    }
  }

  return result;
}

function seriesKey(device: string, metric: MetricKey): string {
  return `${device}:${metric}`;
}

// mergeMetricSeries merges per-device series into a single array of chart data points,
// grouping together timestamps that are within a given tolerance of each other as
// a single point. That allows very slight differences in timestamp to be ignored
// for the purpose of a cleaner plot. For example, devices might all be supposed to
// report data at 10:02, but the actual timestamps are 10:02:00, 10:02:03, and 10:02:01.
// All three of those belong to the logical 10:02:00 timestamp.
function mergeMetricSeries(
  dataByDevice: ChartDataByDevice,
  metrics: MetricKey[],
  presentDevices: string[],
  toleranceMs = 10_000,
) {
  const points: Array<{ timestamp: number; key: string; value: number }> = [];

  for (const device of presentDevices) {
    for (const metric of metrics) {
      const key = seriesKey(device, metric);
      for (const p of dataByDevice[device]?.[metric] ?? []) {
        points.push({ timestamp: p.timestamp, key, value: p.value });
      }
    }
  }

  if (points.length === 0) return [];

  points.sort((a, b) => a.timestamp - b.timestamp);

  // Assign each point to a cluster ID based on proximity to neighbors.
  const clusterIds = new Array<number>(points.length);
  clusterIds[0] = 0;
  let clusterId = 0;

  for (let i = 1; i < points.length; i++) {
    if (points[i].timestamp - points[i - 1].timestamp > toleranceMs) {
      clusterId++;
    }
    clusterIds[i] = clusterId;
  }

  // Group by cluster.
  const clusters = new Map<
    number,
    { sumTs: number; count: number; values: Record<string, number> }
  >();

  for (let i = 0; i < points.length; i++) {
    const cid = clusterIds[i];
    if (!clusters.has(cid)) {
      clusters.set(cid, { sumTs: 0, count: 0, values: {} });
    }
    const c = clusters.get(cid)!;
    c.sumTs += points[i].timestamp;
    c.count++;
    c.values[points[i].key] = points[i].value;
  }

  return Array.from(clusters.values())
    .map((c) => ({ timestamp: Math.round(c.sumTs / c.count), ...c.values }))
    .sort((a, b) => a.timestamp - b.timestamp);
}

const formatTimeTick = (value: number) => {
  const d = new Date(value);
  return d.toLocaleTimeString(undefined, {
    hour12: false,
    hour: "2-digit",
    minute: "2-digit",
  });
};

const DEVICE_COLORS: string[] = [
  "red",
  "pink",
  "grape",
  "violet",
  "indigo",
  "blue",
  "cyan",
  "teal",
  "green",
  "lime",
  "yellow",
  "orange",
];

function colorForDevice(id: string): string {
  const idx = Number(fnv1a(id, { size: 32 })) % DEVICE_COLORS.length;
  return DEVICE_COLORS[idx];
}

function useMeasurements(measurements: Measurement[]) {
  return useMemo(() => normalizeMeasurements(measurements), [measurements]);
}

export function MeasurementChart({
  measurements,
  loading,
}: {
  measurements: Measurement[];
  loading?: boolean;
}): JSX.Element {
  const [searchParams, setSearchParams] = useSearchParams();

  const requestedMetrics = useMemo(
    () => parseMetrics(searchParams.getAll("metric")),
    [searchParams],
  );

  const setMetrics = useCallback(
    (metrics: MetricKey[]) => {
      setSearchParams(
        (prev) => {
          const next = new URLSearchParams(prev);
          next.delete("metric");
          for (const m of metrics) {
            next.append("metric", m);
          }
          return next;
        },
        { replace: true },
      );
    },
    [setSearchParams],
  );

  const dataByDevice = useMeasurements(measurements);

  const deviceNames = useMemo(
    () =>
      Object.fromEntries(measurements.map((m) => [m.deviceId, m.deviceName])),
    [measurements],
  );

  // Device IDs, ordered by name.
  const devices = useMemo(
    () =>
      Object.keys(dataByDevice).sort((a, b) =>
        deviceNames[a].localeCompare(deviceNames[b]),
      ),
    [dataByDevice, deviceNames],
  );

  const [presentDevices, setPresentDevices] = useState<string[]>([]);

  // Derive present devices from data.
  useEffect(() => {
    setPresentDevices((prev) => {
      if (prev.length === 0) return devices;
      return prev.filter((d) => devices.includes(d));
    });
  }, [devices]);

  // Derive present metrics from data.
  const presentMetrics = useMemo<MetricKey[]>(() => {
    const set = new Set<MetricKey>();

    for (const device of Object.values(dataByDevice)) {
      (Object.keys(device) as MetricKey[]).forEach((m) => {
        if (device[m].length > 0) set.add(m);
      });
    }

    return Array.from(set)
      .slice()
      .sort((a, b) => METRIC_ORDER.indexOf(a) - METRIC_ORDER.indexOf(b));
  }, [dataByDevice]);

  // Ensure the selected metrics are present in the data.
  const selectedMetrics = useMemo(() => {
    const valid = requestedMetrics
      .filter((m) => presentMetrics.includes(m))
      .slice(0, MAX_METRICS);
    return valid.length > 0 ? valid : [presentMetrics[0] ?? DEFAULT_METRIC];
  }, [requestedMetrics, presentMetrics]);
  const [leftMetric, rightMetric] = selectedMetrics;

  const chartData = useMemo(
    () => mergeMetricSeries(dataByDevice, selectedMetrics, presentDevices),
    [dataByDevice, selectedMetrics, presentDevices],
  );

  const series = useMemo(
    () =>
      // Filter the sorted list so that toggling a device doesn't reorder lines.
      devices
        .filter((d) => presentDevices.includes(d))
        .flatMap((device) =>
          selectedMetrics.map((metric) => {
            const isRight = metric === rightMetric;
            return {
              name: seriesKey(device, metric),
              metric,
              label:
                selectedMetrics.length > 1
                  ? `${deviceNames[device]} ${METRICS[metric].shortLabel}`
                  : deviceNames[device],
              color: colorForDevice(device),
              // Mantine's left axis has no ID.
              yAxisId: isRight ? "right" : undefined,
              strokeDasharray: isRight ? "5 5" : undefined,
            };
          }),
        ),
    [devices, deviceNames, presentDevices, selectedMetrics, rightMetric],
  );

  // Mantine's valueFormatter gets only the value, so format each tooltip entry
  // here, where the series is known.
  const formatTooltipEntry = (entry: TooltipPayloadEntry) => {
    const name = String(entry.name);
    const line = series.find((s) => s.name === name);
    const value = entry.payload[name];
    if (!line || typeof value !== "number") return entry;
    return {
      ...entry,
      payload: {
        ...entry.payload,
        [name]: value.toFixed(METRICS[line.metric].decimals),
      },
    };
  };

  // Recharts sorts the legend and tooltip by series key by default, which would
  // order devices by ID. Use the order of the series instead.
  const seriesOrder = useMemo(
    () => new Map<unknown, number>(series.map((s, i) => [s.name, i])),
    [series],
  );
  const seriesIndex = (item: { dataKey?: unknown }) =>
    seriesOrder.get(item.dataKey) ?? -1;

  const axisProps = (metric: MetricKey) => ({
    domain: METRICS[metric].yDomain,
    allowDecimals: METRICS[metric].decimals > 0,
    tickFormatter: (value: number) => value.toFixed(METRICS[metric].decimals),
  });
  const axisLabel = (metric: MetricKey) => {
    const { shortLabel, unit } = METRICS[metric];
    if (!rightMetric) return unit;
    return unit ? `${shortLabel} (${unit})` : shortLabel;
  };

  const theme = useMantineTheme();
  const isNarrow = useMediaQuery(`(max-width: ${theme.breakpoints.sm})`);
  return (
    <Stack gap="md">
      {/* Metric selector */}
      <Group gap={5}>
        {presentMetrics.map((k) => (
          <Button
            key={k}
            size="xs"
            variant={selectedMetrics.includes(k) ? "filled" : "default"}
            aria-pressed={selectedMetrics.includes(k)}
            onClick={() => setMetrics(toggleMetric(selectedMetrics, k))}
          >
            {isNarrow ? METRICS[k].shortLabel : METRICS[k].label}
          </Button>
        ))}
      </Group>

      {/* Device toggles */}
      <Group>
        {devices.map((device) => (
          <Checkbox
            key={device}
            label={deviceNames[device]}
            checked={presentDevices.includes(device)}
            onChange={(e) => {
              const checked = e.currentTarget.checked;
              setPresentDevices((prev) =>
                checked ? [...prev, device] : prev.filter((d) => d !== device),
              );
            }}
          />
        ))}
      </Group>

      <div style={{ position: "relative" }}>
        <LineChart
          className={classes.chart}
          h={360}
          data={chartData}
          series={series}
          dataKey="timestamp"
          xAxisProps={{
            scale: "time",
            type: "number",
            domain: ["dataMin", "dataMax"],
            tickFormatter: formatTimeTick,
          }}
          yAxisProps={axisProps(leftMetric)}
          yAxisLabel={axisLabel(leftMetric)}
          withRightYAxis={rightMetric !== undefined}
          rightYAxisProps={rightMetric && axisProps(rightMetric)}
          rightYAxisLabel={rightMetric && axisLabel(rightMetric)}
          strokeWidth={2}
          withDots={false}
          curveType="monotone"
          withTooltip
          tooltipProps={{
            cursor: { strokeDasharray: "3 3" },
            itemSorter: seriesIndex,
            content: ({
              label,
              payload,
            }: {
              label?: string | number;
              payload?: readonly TooltipPayloadEntry[];
            }) => (
              <ChartTooltip
                label={label != null ? formatDate(label as number) : ""}
                payload={payload?.map(formatTooltipEntry)}
                series={series}
              />
            ),
          }}
          withLegend
          legendProps={{
            verticalAlign: "bottom",
            // Use Recharts' legend, which can draw solid and dashed lines.
            content: undefined,
            itemSorter: seriesIndex,
            formatter: (name: string) => (
              <Text span size="sm" c="var(--mantine-color-text)">
                {series.find((s) => s.name === name)?.label}
              </Text>
            ),
          }}
          lineProps={{ legendType: "plainline" }}
          withBrush
          brushProps={{
            tickFormatter: formatTimeTick,
          }}
        />

        {loading && (
          <Center
            style={{
              position: "absolute",
              inset: 0,
              backgroundColor:
                "color-mix(in srgb, var(--mantine-color-body) 60%, transparent)",
              borderRadius: "var(--mantine-radius-md)",
              animation: "fadeIn 300ms ease",
            }}
          >
            <Loader />
          </Center>
        )}
      </div>
    </Stack>
  );
}
