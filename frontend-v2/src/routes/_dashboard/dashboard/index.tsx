import { Suspense } from "react";
import { format, subDays } from "date-fns";
import { queryOptions, useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute, isRedirect } from "@tanstack/react-router";
import { z } from "zod";

import { getDashboardSummaries } from "~/lib/dashboard/summaries.functions";

import { Spinner } from "~/components/custom/spinner/spinner";
import { DashboardStats } from "~/components/dashboard/DashboardStats";
import { DashboardCharts } from "~/components/dashboard/DashboardCharts";
import { DashboardProjects } from "~/components/dashboard/DashboardProjects";
import { DashboardTopCharts } from "~/components/dashboard/dashboard-top-charts";
import {
  ChartsSkeleton,
  ProjectsSkeleton,
  StatsSkeleton,
  TopChartsSkeleton,
} from "~/components/custom/section-skeleton/section-skeleton";

const summariesQueryOptions = (range: { start: string; end: string }) =>
  queryOptions({
    queryKey: ["dashboard", "summaries", range],
    queryFn: ({ signal }) => getDashboardSummaries({ data: range, signal }),
    staleTime: 10 * 60 * 1000,
    refetchInterval: 10 * 60 * 1000,
    refetchOnWindowFocus: true,
    retry: (failureCount, error) =>
      typeof window !== "undefined" && !isRedirect(error) && failureCount < 3,
  });

export const Route = createFileRoute("/_dashboard/dashboard/")({
  validateSearch: z.object({
    start: z.iso.date().optional().catch(undefined),
    end: z.iso.date().optional().catch(undefined),
  }),
  loaderDeps: ({ search: { start, end } }) => ({ start, end }),
  loader: async ({ context: { queryClient }, deps }) => {
    const today = new Date();
    const range = {
      start: deps.start ?? format(subDays(today, 6), "yyyy-MM-dd"),
      end: deps.end ?? format(today, "yyyy-MM-dd"),
    };
    await queryClient.ensureQueryData(summariesQueryOptions(range));
    return range;
  },
  headers: () => ({ "Cache-Control": "no-store" }),
  pendingComponent: Spinner,
  component: DashboardHome,
});

function DashboardHome() {
  const searchParams = Route.useSearch();
  const range = Route.useLoaderData();
  const { data } = useSuspenseQuery(summariesQueryOptions(range));

  return (
    <div className="my-6">
      <main className="main-dashboard space-y-5">
        <Suspense fallback={<StatsSkeleton />}>
          <DashboardStats searchParams={searchParams} data={data} />
        </Suspense>

        <Suspense fallback={<TopChartsSkeleton />}>
          <DashboardTopCharts searchParams={searchParams} data={data} />
        </Suspense>

        <Suspense fallback={<ChartsSkeleton />}>
          <DashboardCharts searchParams={searchParams} data={data} />
        </Suspense>

        <Suspense fallback={<ProjectsSkeleton />}>
          <DashboardProjects searchParams={searchParams} data={data} />
        </Suspense>
      </main>
    </div>
  );
}
