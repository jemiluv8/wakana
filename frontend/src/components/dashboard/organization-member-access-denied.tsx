import { Link } from "@tanstack/react-router";
import { ShieldAlert } from "lucide-react";

import { Button } from "~/components/ui/button";

export function OrganizationMemberAccessDenied({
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
