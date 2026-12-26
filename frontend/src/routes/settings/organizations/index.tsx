import { createFileRoute, Link } from "@tanstack/react-router";
import { Building2, ChevronRight, Plus } from "lucide-react";
import { useState } from "react";

import { useOrganizationAction } from "~/components/settings/organization-actions";
import { Button } from "~/components/ui/button";
import { Input } from "~/components/ui/input";
import { listOrganizations } from "~/lib/organizations.functions";

export const Route = createFileRoute("/settings/organizations/")({
  loader: () => listOrganizations(),
  headers: () => ({ "Cache-Control": "no-store" }),
  component: Organizations,
});

function Organizations() {
  const orgs = Route.useLoaderData();
  const [creating, setCreating] = useState(false);
  const action = useOrganizationAction();
  return (
    <section className="min-w-0 rounded-xl border bg-card text-card-foreground">
      <div className="flex flex-wrap items-center justify-between gap-3 p-5">
        <h2 className="text-lg font-semibold">Organizations</h2>
        <Button
          variant={creating ? "outline" : "default"}
          aria-expanded={creating}
          onClick={() => setCreating(!creating)}
        >
          {creating ? (
            "Cancel"
          ) : (
            <>
              <Plus />
              New organization
            </>
          )}
        </Button>
      </div>
      {creating && (
        <form
          className="grid items-start gap-3 border-t bg-muted/30 p-5 sm:grid-cols-[1fr_auto]"
          onSubmit={(e) => {
            e.preventDefault();
            const form = new FormData(e.currentTarget);
            action.mutate(
              {
                data: {
                  action: "create",
                  name: String(form.get("name")).trim(),
                },
              },
              {
                onSuccess: ({ error }) => {
                  if (!error) setCreating(false);
                },
              }
            );
          }}
        >
          <label className="grid gap-2 text-sm font-medium">
            Name
            <Input
              required
              name="name"
              placeholder="Acme Labs"
              minLength={3}
              maxLength={255}
            />
            <span className="text-xs font-normal text-muted-foreground">
              The organization URL is generated from its name.
            </span>
          </label>
          <Button className="sm:mt-7" disabled={action.isPending}>
            Create
          </Button>
        </form>
      )}
      <table className="w-full table-fixed text-left text-sm">
        <thead className="border-y bg-muted/40 text-xs text-muted-foreground">
          <tr>
            <th className="px-5 py-2 font-medium">Organization</th>
            <th className="w-24 font-medium">Role</th>
            <th className="w-10">
              <span className="sr-only">Open</span>
            </th>
          </tr>
        </thead>
        <tbody className="divide-y">
          {orgs.map((org) => (
            <tr key={org.id} className="relative hover:bg-muted/30">
              <td className="p-5">
                <Link
                  className="flex items-center gap-3 after:absolute after:inset-0"
                  to="/settings/organizations/$slug"
                  params={{ slug: org.slug }}
                >
                  <Building2 className="size-5 shrink-0 text-muted-foreground" />
                  <span className="min-w-0">
                    <span className="block truncate font-medium">
                      {org.name}
                    </span>
                    <span className="block truncate text-xs text-muted-foreground">
                      {org.slug}
                    </span>
                  </span>
                </Link>
              </td>
              <td className="capitalize">{org.role}</td>
              <td>
                <ChevronRight className="size-4 text-muted-foreground" />
              </td>
            </tr>
          ))}
          {!orgs.length && (
            <tr>
              <td
                colSpan={3}
                className="px-5 py-8 text-center text-muted-foreground"
              >
                You haven’t joined any organizations yet.
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </section>
  );
}
