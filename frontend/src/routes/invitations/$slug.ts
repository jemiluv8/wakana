import { createFileRoute } from "@tanstack/react-router";

import { saveInvite } from "~/lib/auth/invitation.server";

export const Route = createFileRoute("/invitations/$slug")({
  server: {
    handlers: {
      GET: ({ request, params }) => {
        const token = new URL(request.url).searchParams.get("token") ?? "";
        const valid = saveInvite(params.slug, token);
        return new Response(null, {
          status: 303,
          headers: {
            Location: valid ? "/invitation" : "/invitation?invalid=true",
            "Cache-Control": "no-store",
            "Referrer-Policy": "no-referrer",
          },
        });
      },
    },
  },
});
