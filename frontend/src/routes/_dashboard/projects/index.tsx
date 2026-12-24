import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { format, subDays } from "date-fns";

import { ProjectsTable } from "~/components/custom/projects/projects-table";
import { Spinner } from "~/components/custom/spinner/spinner";
import { projectsQueryOptions } from "~/lib/dashboard/workspace-queries";

export const Route = createFileRoute("/_dashboard/projects/")({
  validateSearch: (search) => ({
    q: typeof search.q === "string" ? search.q : undefined,
  }),
  loaderDeps: ({ search: { q } }) => ({ q }),
  loader: async ({ context: { queryClient }, deps: { q } }) => {
    await queryClient.ensureQueryData(projectsQueryOptions(q));
    const now = new Date();
    return {
      asOf: now.getTime(),
      start: format(subDays(now, 30), "yyyy-MM-dd"),
      end: format(now, "yyyy-MM-dd"),
    };
  },
  component: RouteComponent,
  pendingComponent: Spinner,
});

function RouteComponent() {
  const { q } = Route.useSearch();
  const { asOf, ...summaryRange } = Route.useLoaderData();
  const { data } = useSuspenseQuery(projectsQueryOptions(q));
  return (
    <div className="my-6">
      <div className="mb-5 flex items-center justify-start">
        <h1 className="text-4xl">Projects</h1>
      </div>
      <ProjectsTable
        projects={data.data ?? []}
        asOf={asOf}
        summaryRange={summaryRange}
      />
    </div>
  );
}
