import { createFileRoute, Link, notFound } from "@tanstack/react-router";
import { ShieldAlert } from "lucide-react";
import { z } from "zod";

import { Spinner } from "~/components/custom/spinner/spinner";
import { DashboardOverview } from "~/components/dashboard/dashboard-overview";
import { isOrganizationSampleMember } from "~/components/dashboard/organization-dashboard";
import { Button } from "~/components/ui/button";
import {
  organizationMemberDashboardSample,
  organizationMemberLineChangesSample,
} from "~/lib/dashboard/organization-member-sample";
import { listOrganizations } from "~/lib/organizations.functions";

export const Route = createFileRoute(
  "/_dashboard/dashboard/organization/$organizationId/$memberId"
)({
  validateSearch: z.object({
    start: z.iso.date().optional().catch(undefined),
    end: z.iso.date().optional().catch(undefined),
  }),
  loader: async ({ params }) => {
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
    if (!isOrganizationSampleMember(params.memberId)) throw notFound();
    return {
      authorized: true as const,
      organization,
      memberId: params.memberId,
    };
  },
  pendingComponent: Spinner,
  component: OrganizationMemberDashboard,
});

function OrganizationMemberDashboard() {
  const page = Route.useLoaderData();
  const searchParams = Route.useSearch();
  if (!page.authorized) {
    return (
      <OrganizationMemberAccessDenied
        organizationName={page.organizationName}
      />
    );
  }
  const { organization, memberId } = page;
  const range = {
    start:
      searchParams.start ??
      organizationMemberDashboardSample.start.slice(0, 10),
    end: searchParams.end ?? organizationMemberDashboardSample.end.slice(0, 10),
  };

  return (
    <DashboardOverview
      data={organizationMemberDashboardSample}
      range={range}
      searchParams={searchParams}
      statsBaseUrl={`/dashboard/organization/${organization.id}/${memberId}`}
      lineChangesSample={organizationMemberLineChangesSample}
    />
  );
}

function OrganizationMemberAccessDenied({
  organizationName,
}: {
  organizationName: string;
}) {
  return (
    <div className="main-dashboard flex min-h-[60vh] items-center justify-center px-4 py-12">
      <section className="w-full max-w-lg rounded-2xl border bg-card p-6 text-center text-card-foreground shadow-sm sm:p-9">
        <div className="mx-auto mb-5 flex size-12 items-center justify-center rounded-full bg-muted text-muted-foreground">
          <ShieldAlert className="size-6" aria-hidden="true" />
        </div>
        <p className="text-sm font-medium text-muted-foreground">
          {organizationName}
        </p>
        <h1 className="mt-2 text-2xl font-semibold tracking-tight">
          Not authorized
        </h1>
        <p className="mx-auto mt-3 max-w-sm text-sm leading-6 text-muted-foreground">
          Only organization owners and admins can view another member’s
          dashboard. You can still view your own personal dashboard.
        </p>
        <div className="mt-7 flex flex-col-reverse justify-center gap-2 sm:flex-row">
          <Button
            type="button"
            variant="outline"
            onClick={() => window.history.back()}
          >
            Go back
          </Button>
          <Button asChild>
            <Link to="/dashboard">Start over</Link>
          </Button>
        </div>
      </section>
    </div>
  );
}
