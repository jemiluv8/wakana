import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { format, subDays } from "date-fns";
import startCase from "lodash/startCase";
import { z } from "zod";

import { ActivityCategoriesChart } from "~/components/charts/ActivityCategoriesChart";
import { DailyCodingSummaryLineChart } from "~/components/charts/DailyCodingSummaryLineChart";
import { DailyLineChangesChart } from "~/components/charts/DailyLineChangesChart";
import { WBarChart } from "~/components/charts/WBarChart";
import FileActivityTreemapVisx from "~/components/custom/projects/file-activity-tree-map";
import { ProjectFiles } from "~/components/custom/projects/project-files";
import { Spinner } from "~/components/custom/spinner/spinner";
import { DashboardStats } from "~/components/dashboard/DashboardStats";
import { VITE_PUBLIC_API_URL } from "~/config";
import { summariesQueryOptions } from "~/lib/dashboard/workspace-queries";
import { useAuth } from "~/lib/providers/auth-provider";
import { makePieChartDataFromRawApiResponse } from "~/lib/utils";

export const Route = createFileRoute("/_dashboard/projects/$id")({
  validateSearch: z.object({
    start: z.iso.date().optional().catch(undefined),
    end: z.iso.date().optional().catch(undefined),
  }),
  loaderDeps: ({ search: { start, end } }) => ({ start, end }),
  loader: async ({ context: { queryClient }, params: { id }, deps }) => {
    const today = new Date();
    const range = {
      start: deps.start ?? format(subDays(today, 7), "yyyy-MM-dd"),
      end: deps.end ?? format(today, "yyyy-MM-dd"),
      project: id,
    };
    await queryClient.ensureQueryData(summariesQueryOptions(range));
    return range;
  },
  pendingComponent: Spinner,
  component: RouteComponent,
});

function RouteComponent() {
  const { user, token } = useAuth();
  const { id } = Route.useParams();
  const search = Route.useSearch();
  const range = Route.useLoaderData();
  const { data: durationData } = useSuspenseQuery(summariesQueryOptions(range));
  const files = durationData.data.flatMap((day) => day.entities ?? []);
  return (
    <div className="min-w-0 space-y-4 px-3 py-4 sm:px-5 md:px-0 md:py-6">
      <div className="flex items-center justify-between gap-3">
        <h1 className="min-w-0 text-2xl font-bold wrap-anywhere sm:text-3xl">
          {startCase(id)}
        </h1>
        <div>
          {user && token ? (
            <img
              className="with-url-src"
              src={`${VITE_PUBLIC_API_URL}/badge/${user.id}/project:${id}/interval:all_time?label=total&token=${encodeURIComponent(token)}`}
              alt="Badge"
              width={150}
              height={20}
            />
          ) : null}
        </div>
      </div>
      <DashboardStats
        searchParams={search}
        data={durationData}
        baseUrl={`/projects/${encodeURIComponent(id)}`}
      />
      <div className="space-y-4">
        <section className="charts-grid">
          <div className="chart-box min-h-52">
            <DailyCodingSummaryLineChart data={durationData.data} />
          </div>
          <div className="chart-box min-h-52">
            <ActivityCategoriesChart data={durationData.data} />
          </div>
        </section>
        <DailyLineChangesChart range={range} />
        <section className="charts-grid project-chart-labels">
          <div className="chart-box">
            <WBarChart
              title="Languages"
              data={makePieChartDataFromRawApiResponse(
                durationData.data,
                "languages"
              )}
              colorNamespace="languages"
              durationSubtitle="Languages used over the "
            />
          </div>
          <div className="chart-box">
            <WBarChart
              title="Editors"
              data={makePieChartDataFromRawApiResponse(
                durationData.data,
                "editors"
              )}
              colorNamespace="editors"
              durationSubtitle="Editors used over the "
            />
          </div>
        </section>
        <FileActivityTreemapVisx rawData={files} />
        <section className="charts-grid">
          <div className="flex justify-center">
            <ProjectFiles
              data={durationData.data}
              field="entities"
              title="Files"
              showCopy={true}
            />
          </div>
          <div className="flex justify-center">
            <ProjectFiles
              data={durationData.data}
              field="branches"
              title="Branches"
            />
          </div>
        </section>
      </div>
    </div>
  );
}
