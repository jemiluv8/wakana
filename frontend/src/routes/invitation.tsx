import { useMutation, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { useServerFn } from "@tanstack/react-start";
import { Building2 } from "lucide-react";
import { toast } from "sonner";

import { Button } from "~/components/ui/button";
import {
  decideInvitation,
  dismissInvitation,
  previewInvitation,
} from "~/lib/organizations.functions";

export const Route = createFileRoute("/invitation")({
  validateSearch: (search) => ({
    invalid: search.invalid === true || undefined,
  }),
  loaderDeps: ({ search }) => ({ invalid: search.invalid }),
  loader: ({ deps }) => (deps.invalid ? null : previewInvitation()),
  headers: () => ({
    "Cache-Control": "no-store",
    "Referrer-Policy": "no-referrer",
  }),
  component: Invitation,
});

function Invitation() {
  const invite = Route.useLoaderData();
  const navigate = useNavigate();
  const cache = useQueryClient();
  const dismiss = useServerFn(dismissInvitation);
  const act = useServerFn(decideInvitation);
  const decision = useMutation({
    mutationFn: act,
    onSuccess: async (done, { data }) => {
      if (!done) {
        toast.error(
          "This invitation is no longer valid. Reopen the latest email."
        );
        return;
      }
      cache.removeQueries({ queryKey: ["organizations"] });
      toast.success(
        data.action === "accept"
          ? "You joined " + invite?.name
          : "Invitation declined"
      );
      await navigate({
        to: "/dashboard",
        replace: true,
      });
    },
    onError: () => toast.error("Unable to respond. Please try again."),
  });
  return (
    <main className="grid min-h-screen place-items-center bg-muted/25 p-5">
      <div className="w-full max-w-md rounded-2xl border bg-card p-8 text-center shadow-sm">
        <Building2 className="mx-auto mb-5 size-10" />
        {invite ? (
          <>
            <h1 className="break-words text-2xl font-semibold">
              Join {invite.name}
            </h1>
            <p className="my-4 text-sm text-muted-foreground">
              You’ve been invited to join this organization on Wakana as{" "}
              <strong className="break-all text-foreground">
                {invite.email}
              </strong>
              .
            </p>
            <p className="my-4 text-sm text-muted-foreground">
              By accepting, you share your recorded activity, including past
              project names and line counts, with organization members.
            </p>
            <div className="flex flex-wrap justify-center gap-3 py-3">
              <Button
                variant="outline"
                disabled={decision.isPending}
                onClick={() =>
                  decision.mutate({
                    data: { key: invite.key, action: "reject" },
                  })
                }
              >
                Decline
              </Button>
              <Button
                disabled={decision.isPending}
                onClick={() =>
                  decision.mutate({
                    data: { key: invite.key, action: "accept" },
                  })
                }
              >
                Accept invitation
              </Button>
            </div>
            <p className="mt-3 text-xs text-muted-foreground">
              Expires {invite.expires_at.slice(0, 10)} UTC
            </p>
          </>
        ) : (
          <>
            <h1 className="text-xl font-semibold">Invitation unavailable</h1>
            <p className="my-4 text-sm text-muted-foreground">
              This invitation may have expired or already been used. Sign in
              with the email address that received the latest invitation.
            </p>
            <div className="flex flex-wrap justify-center gap-2">
              <Button variant="outline" onClick={() => void dismiss()}>
                Dismiss
              </Button>
              <Button asChild>
                <Link to="/auth/login">Switch account</Link>
              </Button>
            </div>
          </>
        )}
      </div>
    </main>
  );
}
