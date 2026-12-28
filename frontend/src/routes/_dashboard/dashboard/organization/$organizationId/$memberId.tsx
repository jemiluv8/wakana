import { createFileRoute, Link, notFound } from "@tanstack/react-router";
import { z } from "zod";

import { Spinner } from "~/components/custom/spinner/spinner";
import { DashboardOverview } from "~/components/dashboard/dashboard-overview";
import { OrganizationMemberAccessDenied } from "~/components/dashboard/organization-member-access-denied";
import {
  getOrganizationMemberSummary,
  listOrganizations,
} from "~/lib/organizations.functions";
import { ApiError } from "~/types";

export const Route = createFileRoute(
  "/_dashboard/dashboard/organization/$organizationId/$memberId"
)({
  validateSearch: z.object({
    start: z.iso.date().optional().catch(undefined),
    end: z.iso.date().optional().catch(undefined),
  }),
  loaderDeps: ({ search: { start, end } }) => ({ start, end }),
  loader: async ({ params, deps }) => {
    const organizations = await listOrganizations();
    const organization = organizations.find(
      (candidate) => candidate.id === params.organizationId
    );
    if (!organization) throw notFound();
    if (!["owner", "admin"].includes(organization.role)) {
      return {
        authorized: false as const,
        organizationName: organization.name,
      };
    }
    try {
      const report = await getOrganizationMemberSummary({
        data: { slug: organization.slug, memberId: params.memberId, ...deps },
      });
      return { authorized: true as const, organization, report };
    } catch (error) {
      if (error instanceof ApiError && error.status === 404) throw notFound();
      if (error instanceof ApiError && error.status === 403) {
        return {
          authorized: false as const,
          organizationName: organization.name,
        };
      }
      throw error;
    }
  },
  pendingComponent: Spinner,
  component: OrganizationMemberDashboard,
});

function OrganizationMemberDashboard() {
  const page = Route.useLoaderData();
  const { memberId } = Route.useParams();
  if (!page.authorized) {
    return (
      <OrganizationMemberAccessDenied
        organizationName={page.organizationName}
      />
    );
  }
  const { organization, report } = page;
  const range = { start: report.start, end: report.end };

  return (
    <DashboardOverview
      data={report.summaries}
      range={range}
      searchParams={range}
      statsBaseUrl={`/dashboard/organization/${organization.id}/${memberId}`}
      dayBaseUrl={`/dashboard/organization/${organization.id}/${memberId}/day`}
      lineChanges={report.daily_line_changes}
      reportingTimeZone={report.timezone}
      header={
        <header className="space-y-1">
          <Link
            to="/dashboard"
            search={{ ...range, organization: organization.slug }}
            className="text-sm text-muted-foreground hover:underline"
          >
            {organization.name}
          </Link>
          <h1 className="text-xl font-semibold">{report.name}</h1>
        </header>
      }
    />
  );
}
