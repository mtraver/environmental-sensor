import type { JSX } from "react";
import { useMemo } from "react";
import { Center, Loader, ScrollArea, Table, Text } from "@mantine/core";
import type { LatestQuery } from "../types/__generated__/graphql";
import { AQIBadge } from "./aqibadge";
import { METRICS, METRIC_ORDER } from "../lib/metrics";
import type { MetricKey } from "../lib/metrics";
import { useRelativeTime } from "../lib/time";
import classes from "../css/latestmeasurementstable.module.css";

function DeviceCell({
  deviceName,
  timestamp,
}: {
  deviceName: string;
  timestamp: string;
}): JSX.Element {
  const relativeTime = useRelativeTime(timestamp);
  return (
    <Table.Td className={classes.stickyColumn} style={{ whiteSpace: "nowrap" }}>
      <Text size="sm" fw={500}>
        {deviceName}
      </Text>
      <Text size="xs" c="dimmed">
        {relativeTime}
      </Text>
    </Table.Td>
  );
}

function MetricCellContent({
  metric,
  measurement,
}: {
  metric: MetricKey;
  measurement: LatestMeasurement;
}): JSX.Element {
  const value = measurement[metric];
  if (value == null) {
    return (
      <Text size="sm" c="dimmed">
        —
      </Text>
    );
  }

  const config = METRICS[metric];
  if (config.cellRenderer === "aqiBadge") {
    return <AQIBadge aqi={value as number} />;
  }

  return <Text size="sm">{(value as number).toFixed(config.decimals)}</Text>;
}

function MetricCell({
  metric,
  measurement,
}: {
  metric: MetricKey;
  measurement: LatestMeasurement;
}): JSX.Element {
  return (
    <Table.Td style={{ whiteSpace: "nowrap" }}>
      <MetricCellContent metric={metric} measurement={measurement} />
    </Table.Td>
  );
}

type LatestMeasurement = LatestQuery["latest"][number];

interface LatestTableProps {
  measurements: LatestMeasurement[];
  loading?: boolean;
}

export function LatestMeasurementsTable({
  measurements,
  loading,
}: LatestTableProps): JSX.Element {
  const rows = useMemo(
    () =>
      [...measurements].sort((a, b) =>
        a.deviceName.localeCompare(b.deviceName),
      ),
    [measurements],
  );

  const presentMetrics = useMemo(
    () => METRIC_ORDER.filter((m) => measurements.some((r) => r[m] != null)),
    [measurements],
  );

  return (
    <div style={{ position: "relative" }}>
      <ScrollArea>
        <Table striped="odd" miw={890}>
          <Table.Thead>
            <Table.Tr>
              <Table.Th className={classes.stickyColumn}>Device</Table.Th>
              {presentMetrics.map((m) => (
                <Table.Th key={m} style={{ whiteSpace: "nowrap" }}>
                  {METRICS[m].shortLabel}
                  {METRICS[m].unit && (
                    <Text span c="dimmed" size="xs">
                      {" "}
                      {METRICS[m].unit}
                    </Text>
                  )}
                </Table.Th>
              ))}
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {rows.map((row) => (
              <Table.Tr key={row.deviceId}>
                <DeviceCell
                  deviceName={row.deviceName}
                  timestamp={row.timestamp}
                />
                {presentMetrics.map((m) => (
                  <MetricCell key={m} metric={m} measurement={row} />
                ))}
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </ScrollArea>
      {loading && (
        <Center
          style={{
            position: "absolute",
            inset: 0,
            backgroundColor:
              "color-mix(in srgb, var(--mantine-color-body) 60%, transparent)",
          }}
        >
          <Loader size="sm" />
        </Center>
      )}
    </div>
  );
}
