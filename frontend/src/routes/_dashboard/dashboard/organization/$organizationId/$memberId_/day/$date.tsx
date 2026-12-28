import { createFileRoute, Link, notFound } from "@tanstack/react-router";
import { z } from "zod";

import { Spinner } from "~/components/custom/spinner/spinner";
import { OrganizationMemberAccessDenied } from "~/components/dashboard/organization-member-access-denied";
import { DayDashboard } from "~/components/day-dashboard/day-dashboard";
import { FocusDashboard } from "~/components/day-dashboard/focus-dashboard";
import { todayInTimezone } from "~/lib/dashboard/day";
import {
  getOrganizationMemberDurations,
  listOrganizations,
} from "~/lib/organizations.functions";
import { ApiError } from "~/types";

export const Route = createFileRoute(
  "/_dashboard/dashboard/organization/$organizationId/$memberId_/day/$date"
)({
  validateSearch: z.object({
    view: z.literal("focus").optional().catch(undefined),
  }),
  loaderDeps: ({ search }) => ({ focus: search.view === "focus" }),
  loader: async ({ params, deps, abortController }) => {
    const { date, memberId, organizationId } = params;
    if (!z.iso.date().safeParse(date).success) throw notFound();
    const organizations = await listOrganizations({
      signal: abortController.signal,
    });
    const organization = organizations.find((org) => org.id === organizationId);
    if (!organization) throw notFound();

    try {
      const durations = await getOrganizationMemberDurations({
        data: { slug: organization.slug, memberId, date, focus: deps.focus },
        signal: abortController.signal,
      });
      return { organization, durations };
    } catch (error) {
      if (error instanceof ApiError) {
        if (error.status === 404) throw notFound();
        if (error.status === 403) return { organization, durations: null };
      }
      throw error;
    }
  },
  pendingComponent: Spinner,
  component: MemberDayPage,
});

function MemberDayPage() {
  const { date, memberId, organizationId } = Route.useParams();
  const { view } = Route.useSearch();
  const { organization, durations } = Route.useLoaderData();
  if (!durations) {
    return (
      <OrganizationMemberAccessDenied organizationName={organization.name} />
    );
  }

  const member = { organizationId, memberId };

  return (
    <>
      <Link
        to="/dashboard/organization/$organizationId/$memberId"
        params={{ organizationId, memberId }}
        className="mx-4 mt-4 inline-block text-sm text-muted-foreground hover:underline"
      >
        Back to member dashboard
      </Link>
      {view === "focus" ? (
        <FocusDashboard
          key={date}
          date={date}
          data={{
            entries: durations.data,
            timezone: durations.timezone,
            canGoNext: date < todayInTimezone(durations.timezone),
          }}
          member={member}
        />
      ) : (
        <DayDashboard date={date} data={durations} member={member} />
      )}
    </>
  );
}
