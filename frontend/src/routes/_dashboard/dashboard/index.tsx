import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { format, subDays } from "date-fns";
import { z } from "zod";

import { Spinner } from "~/components/custom/spinner/spinner";
import { DashboardOverview } from "~/components/dashboard/dashboard-overview";
import { OrganizationDashboard } from "~/components/dashboard/organization-dashboard";
import { summariesQueryOptions } from "~/lib/dashboard/workspace-queries";
import { listOrganizations } from "~/lib/organizations.functions";

export const Route = createFileRoute("/_dashboard/dashboard/")({
  validateSearch: z.object({
    start: z.iso.date().optional().catch(undefined),
    end: z.iso.date().optional().catch(undefined),
    organization: z
      .string()
      .regex(/^[a-z0-9]{3,255}$/)
      .optional()
      .catch(undefined),
  }),
  loaderDeps: ({ search: { start, end, organization } }) => ({
    start,
    end,
    organization,
  }),
  loader: async ({ context: { queryClient }, deps }) => {
    const today = new Date();
    const range = {
      start: deps.start ?? format(subDays(today, 6), "yyyy-MM-dd"),
      end: deps.end ?? format(today, "yyyy-MM-dd"),
    };
    if (deps.organization) {
      const organizations = await listOrganizations();
      const organization = organizations.find(
        (org) => org.slug === deps.organization
      );
      if (organization) return { range, organization };
    }
    await queryClient.ensureQueryData(summariesQueryOptions(range));
    return { range, organization: null };
  },
  pendingComponent: Spinner,
  component: DashboardHome,
});

function DashboardHome() {
  const searchParams = Route.useSearch();
  const { range, organization } = Route.useLoaderData();
  if (organization) {
    return (
      <OrganizationDashboard
        organization={organization}
        searchParams={searchParams}
      />
    );
  }
  return <PersonalDashboard range={range} searchParams={searchParams} />;
}

function PersonalDashboard({
  range,
  searchParams,
}: {
  range: { start: string; end: string };
  searchParams: Record<string, unknown>;
}) {
  const { data } = useSuspenseQuery(summariesQueryOptions(range));

  return (
    <DashboardOverview data={data} range={range} searchParams={searchParams} />
  );
}
