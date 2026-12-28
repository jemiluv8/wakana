import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowLeft, MailPlus, RefreshCw } from "lucide-react";

import { useOrganizationAction } from "~/components/settings/organization-actions";
import { Button } from "~/components/ui/button";
import { Input } from "~/components/ui/input";
import { organizationDetail } from "~/lib/organizations.functions";

export const Route = createFileRoute("/settings/organizations/$slug")({
  loader: ({ params }) => organizationDetail({ data: params.slug }),
  headers: () => ({ "Cache-Control": "no-store" }),
  component: Organization,
});

function Organization() {
  const { org, members, invitations } = Route.useLoaderData();
  const action = useOrganizationAction();
  const timezones = Intl.supportedValuesOf("timeZone");
  const rows = [
    ...members.map((m) => ({ ...m, status: "accepted", id: "" })),
    ...invitations.map((i) => ({ ...i, role: "member" })),
  ];
  return (
    <section className="grid min-w-0 gap-4">
      <Link
        className="flex items-center gap-2 text-sm text-muted-foreground hover:text-foreground"
        to="/settings/organizations"
      >
        <ArrowLeft className="size-4" />
        Organizations
      </Link>
      <div className="min-w-0 overflow-hidden rounded-xl border bg-card">
        <div className="grid gap-1 p-5">
          <h2 className="break-words text-xl font-semibold">{org.name}</h2>
          <p className="text-sm text-muted-foreground">
            Your role · <span className="capitalize">{org.role}</span>
          </p>
          {org.description && (
            <p className="break-words text-sm">{org.description}</p>
          )}
        </div>
        {org.role === "owner" ? (
          <form
            key={org.timezone}
            className="grid gap-2 border-t p-5"
            onSubmit={(event) => {
              event.preventDefault();
              const timezone = String(
                new FormData(event.currentTarget).get("timezone")
              ).trim();
              action.mutate({
                data: { action: "timezone", slug: org.slug, timezone },
              });
            }}
          >
            <label
              htmlFor="organization-timezone"
              className="text-sm font-medium"
            >
              Reporting time zone
            </label>
            <div className="flex flex-wrap gap-2">
              <select
                id="organization-timezone"
                name="timezone"
                defaultValue={org.timezone}
                className="h-9 min-w-40 flex-1 rounded-md border border-input bg-background px-3 text-sm focus-visible:outline-2 focus-visible:outline-ring"
                required
                aria-describedby="organization-timezone-help"
              >
                <option value="UTC">UTC</option>
                {org.timezone !== "UTC" &&
                  !timezones.includes(org.timezone) && (
                    <option value={org.timezone}>{org.timezone}</option>
                  )}
                {timezones
                  .filter((zone) => zone !== "UTC")
                  .map((zone) => (
                    <option key={zone} value={zone}>
                      {zone}
                    </option>
                  ))}
              </select>
              <Button disabled={action.isPending}>Save time zone</Button>
            </div>
            <p
              id="organization-timezone-help"
              className="text-xs text-muted-foreground"
            >
              Sets the day boundaries for organization reports.
            </p>
          </form>
        ) : (
          <p className="border-t p-5 text-sm">
            Reporting time zone · {org.timezone}
          </p>
        )}
        {org.role === "owner" && (
          <form
            className="grid gap-2 border-t p-5"
            onSubmit={(e) => {
              e.preventDefault();
              const form = e.currentTarget;
              action.mutate(
                {
                  data: {
                    slug: org.slug,
                    action: "invite",
                    email: String(new FormData(form).get("email")).trim(),
                  },
                },
                {
                  onSuccess: ({ error }) => {
                    if (!error) form.reset();
                  },
                }
              );
            }}
          >
            <label htmlFor="recipient" className="text-sm font-medium">
              Invite a member
            </label>
            <div className="flex flex-wrap gap-2">
              <Input
                id="recipient"
                name="email"
                className="min-w-40 flex-1"
                type="email"
                required
                placeholder="name@company.com"
              />
              <Button disabled={action.isPending}>
                <MailPlus />
                Send invitation
              </Button>
            </div>
            <p className="text-xs text-muted-foreground">
              Use the email address associated with their Wakana account.
            </p>
          </form>
        )}
        {org.role !== "member" && (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="border-y bg-muted/40 text-xs text-muted-foreground">
                <tr>
                  <th className="px-5 py-2 font-medium">
                    Members &amp; invitations
                  </th>
                  <th className="font-medium">Status</th>
                  <th>
                    <span className="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {rows.map((row) => (
                  <tr key={row.id || row.email}>
                    <td className="break-all px-5 py-3">
                      {row.email}
                      <span className="block text-xs capitalize text-muted-foreground">
                        {row.role}
                      </span>
                    </td>
                    <td>
                      <span
                        className={`inline-flex rounded-full px-2 py-1 text-xs font-medium capitalize ${row.status === "accepted" ? "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400" : row.status === "pending" ? "bg-amber-500/10 text-amber-700 dark:text-amber-400" : "bg-muted text-muted-foreground"}`}
                      >
                        {row.status}
                      </span>
                    </td>
                    <td className="px-3 text-right">
                      {row.id && row.status !== "declined" && (
                        <Button
                          variant="ghost"
                          size="sm"
                          disabled={action.isPending}
                          aria-label={"Resend invitation to " + row.email}
                          onClick={() =>
                            action.mutate({
                              data: {
                                slug: org.slug,
                                action: "resend",
                                id: row.id,
                              },
                            })
                          }
                        >
                          <RefreshCw />
                          <span className="hidden sm:inline">Resend</span>
                        </Button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </section>
  );
}
