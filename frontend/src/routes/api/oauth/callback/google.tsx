import { useQueryClient } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useEffect, useRef } from "react";
import { toast } from "sonner";

import { verifyGoogleLogin } from "~/lib/oauth/google.functions";
import { useAuth } from "~/lib/providers/auth-provider";

export const Route = createFileRoute("/api/oauth/callback/google")({
  headers: () => ({
    "Cache-Control": "no-store",
    "Referrer-Policy": "no-referrer",
  }),
  component: GoogleCallback,
});

function GoogleCallback() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { setSession } = useAuth();
  const started = useRef(false);

  useEffect(() => {
    if (started.current) {
      return;
    }
    started.current = true;

    async function signIn() {
      const params = new URLSearchParams(window.location.search);
      const code = params.get("code");
      const state = params.get("state");
      if (params.has("error") || !code || !state) {
        toast.error("Google sign-in was cancelled or could not be completed.");
        await navigate({ to: "/auth/login", replace: true });
        return;
      }

      try {
        const session = await verifyGoogleLogin({ data: { code, state } });
        queryClient.removeQueries({ queryKey: ["dashboard"] });
        setSession({ token: session.token, user: session.user });
        await navigate({
          to: session.resumeInvite ? "/invitation" : "/dashboard",
          replace: true,
        });
      } catch (error) {
        toast.error(
          error instanceof Error ? error.message : "Google sign-in failed."
        );
        await navigate({ to: "/auth/login", replace: true });
      }
    }

    void signIn();
  }, [navigate, queryClient, setSession]);

  return (
    <p role="status" className="p-6 text-center">
      Signing in with Google…
    </p>
  );
}
