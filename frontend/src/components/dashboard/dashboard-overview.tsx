import { type ReactNode, Suspense } from "react";

import { DailyLineChangesChart } from "~/components/charts/DailyLineChangesChart";
import {
  ChartsSkeleton,
  ProjectsSkeleton,
  StatsSkeleton,
  TopChartsSkeleton,
} from "~/components/custom/section-skeleton/section-skeleton";
import { DashboardTopCharts } from "~/components/dashboard/dashboard-top-charts";
import { DashboardCharts } from "~/components/dashboard/DashboardCharts";
import { DashboardProjects } from "~/components/dashboard/DashboardProjects";
import { DashboardStats } from "~/components/dashboard/DashboardStats";
import type { LineChanges } from "~/lib/dashboard/insights.functions";
import type { SummariesApiResponse } from "~/types";

export function DashboardOverview({
  data,
  range,
  searchParams,
  statsBaseUrl,
  lineChanges,
  reportingTimeZone,
  dayBaseUrl,
  header,
}: {
  data: SummariesApiResponse;
  range: { start: string; end: string };
  searchParams: Record<string, unknown>;
  statsBaseUrl?: string;
  lineChanges?: Record<string, LineChanges>;
  reportingTimeZone?: string;
  dayBaseUrl?: string;
  header?: ReactNode;
}) {
  return (
    <div className="main-dashboard min-w-0 space-y-4 px-3 py-4 sm:px-5 md:px-0 md:py-6">
      {header}
      <Suspense fallback={<StatsSkeleton />}>
        <DashboardStats
          searchParams={searchParams}
          data={data}
          baseUrl={statsBaseUrl}
          timeZone={reportingTimeZone}
          dayBaseUrl={dayBaseUrl}
        />
      </Suspense>

      <Suspense fallback={<TopChartsSkeleton />}>
        <DashboardTopCharts searchParams={searchParams} data={data} />
      </Suspense>

      <DailyLineChangesChart range={range} lineChanges={lineChanges} />

      <Suspense fallback={<ChartsSkeleton />}>
        <DashboardCharts searchParams={searchParams} data={data} />
      </Suspense>

      <Suspense fallback={<ProjectsSkeleton />}>
        <DashboardProjects
          searchParams={searchParams}
          data={data}
          readOnly={reportingTimeZone !== undefined}
        />
      </Suspense>
    </div>
  );
}
