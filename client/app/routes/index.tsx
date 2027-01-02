import type { JSX } from "react";
import { useCallback, useEffect, useMemo } from "react";
import { useSearchParams } from "react-router";
import { gql } from "@apollo/client";
import type { TypedDocumentNode } from "@apollo/client";
import { useQuery } from "@apollo/client/react";
import {
  ActionIcon,
  Card,
  Group,
  Stack,
  Text,
  useMantineTheme,
} from "@mantine/core";
import { ArrowsClockwise } from "@phosphor-icons/react";
import type {
  GetMeasurementsQuery,
  LatestQuery,
  MeasurementFieldsFragment,
} from "../types/__generated__/graphql.ts";
import {
  formatDateForURLParams,
  parseDateFromURLParams,
  parseRelativeTime,
} from "../lib/time";
import { LatestMeasurementsTable } from "../components/latestmeasurementstable";
import { MeasurementChart } from "../components/measurementchart";
import type { TimeRange } from "../components/timerangeselector";
import { TimeRangeSelector } from "../components/timerangeselector";

const MEASUREMENT_FIELDS: TypedDocumentNode<MeasurementFieldsFragment> = gql`
  fragment MeasurementFields on Measurement {
    deviceId
    deviceName
    timestamp
    uploadTimestamp
    temp
    pm1
    pm25
    pm4
    pm10
    aqi
    rh
    co2
    vocIndex
    noxIndex
    hcho
  }
`;

const GET_MEASUREMENTS: TypedDocumentNode<GetMeasurementsQuery> = gql`
  query GetMeasurements($startTime: DateTime!, $endTime: DateTime) {
    measurements(startTime: $startTime, endTime: $endTime) {
      ...MeasurementFields
    }
  }
  ${MEASUREMENT_FIELDS}
`;

const LATEST: TypedDocumentNode<LatestQuery> = gql`
  query Latest {
    latest {
      ...MeasurementFields
    }
  }
  ${MEASUREMENT_FIELDS}
`;

const LATEST_REFETCH_INTERVAL_MS = 60_000;

const DEFAULT_TIME_RANGE: TimeRange = {
  type: "relative",
  ms: 12 * 60 * 60 * 1000,
  label: "12h",
};

function timeRangeToParams(range: TimeRange): Record<string, string> {
  if (range.type === "relative") {
    return { range: range.label };
  }

  return {
    from: formatDateForURLParams(range.from),
    to: formatDateForURLParams(range.to),
  };
}

function timeRangeFromParams(params: URLSearchParams): TimeRange | null {
  const from = params.get("from");
  const to = params.get("to");
  if (from && to) {
    const fromMs = parseDateFromURLParams(from);
    const toMs = parseDateFromURLParams(to);
    if (!Number.isNaN(fromMs) && !Number.isNaN(toMs)) {
      return { type: "absolute", from: fromMs, to: toMs };
    }
  }

  const range = params.get("range");
  if (range) {
    const ms = parseRelativeTime(range);
    if (ms !== null) {
      return { type: "relative", ms, label: range };
    }
  }

  return null;
}

export default function Index(): JSX.Element {
  const [searchParams, setSearchParams] = useSearchParams();
  const timeRange: TimeRange = useMemo(
    () => timeRangeFromParams(searchParams) ?? DEFAULT_TIME_RANGE,
    [searchParams],
  );

  const setTimeRange = useCallback(
    (range: TimeRange) => {
      setSearchParams(
        (prev) => {
          const next = new URLSearchParams(prev);
          next.delete("range");
          next.delete("from");
          next.delete("to");
          for (const [k, v] of Object.entries(timeRangeToParams(range))) {
            next.set(k, v);
          }
          return next;
        },
        { replace: true },
      );
    },
    [setSearchParams],
  );

  const queryParams = useMemo(() => {
    if (timeRange.type === "absolute") {
      return {
        startTime: new Date(timeRange.from),
        endTime: new Date(timeRange.to),
      };
    } else {
      return { startTime: new Date(Date.now() - timeRange.ms) };
    }
  }, [timeRange]);

  // Get chart data.
  const { error, loading, data, previousData } = useQuery(GET_MEASUREMENTS, {
    variables: queryParams,
  });
  const displayData = data ?? previousData;

  // Get latest measurement data.
  const {
    error: latestError,
    loading: latestLoading,
    data: latestData,
    refetch: refetchLatest,
  } = useQuery(LATEST);

  // Refetch latest measurement data at intervals as long as the page is visible.
  useEffect(() => {
    const tick = () => {
      if (!document.hidden) refetchLatest();
    };
    const id = setInterval(tick, LATEST_REFETCH_INTERVAL_MS);
    return () => clearInterval(id);
  }, []);

  const theme = useMantineTheme();
  return (
    <>
      <Card withBorder radius="md" p="md">
        <Stack gap="md">
          <Group>
            <TimeRangeSelector value={timeRange} onChange={setTimeRange} />
          </Group>

          {error ? (
            <Text c="red">Error: {error.message}</Text>
          ) : (
            <MeasurementChart
              measurements={displayData?.measurements ?? []}
              loading={loading}
            />
          )}
        </Stack>
      </Card>

      <Card withBorder radius="md" p="md">
        <Stack gap="sm">
          <Group justify="space-between" align="flex-start" mb="sm">
            <Text fw={600} mb="sm">
              Latest Readings
            </Text>
            <ActionIcon
              variant="subtle"
              size="sm"
              onClick={() => refetchLatest()}
              loading={latestLoading}
              aria-label="Refresh"
            >
              <ArrowsClockwise size={theme.fontSizes.md} />
            </ActionIcon>
          </Group>

          {latestError ? (
            <Text c="red">Error: {latestError.message}</Text>
          ) : (
            <LatestMeasurementsTable
              measurements={latestData?.latest ?? []}
              loading={latestLoading}
            />
          )}
        </Stack>
      </Card>
    </>
  );
}
