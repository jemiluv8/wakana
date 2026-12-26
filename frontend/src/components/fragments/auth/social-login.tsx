import * as React from "react";
import { toast } from "sonner";

import { Icons } from "~/components/icons";
import { buttonVariants } from "~/components/ui/button";
import { startGithubLoginFlow } from "~/lib/oauth/github";
import { startGoogleLogin } from "~/lib/oauth/google.functions";
import { cn } from "~/lib/utils";

export function SocialLogin({
  className,
  ...props
}: React.HTMLAttributes<HTMLDivElement>) {
  const [isGitHubLoading, setIsGitHubLoading] = React.useState(false);

  const [isGoogleLoading, setIsGoogleLoading] = React.useState(false);
  const googleEnabled = Boolean(
    import.meta.env.VITE_GOOGLE_CLIENT_ID &&
    import.meta.env.VITE_GOOGLE_REDIRECT_URI
  );

  async function signInWithGoogle() {
    setIsGoogleLoading(true);
    try {
      window.location.assign(await startGoogleLogin());
    } catch {
      setIsGoogleLoading(false);
      toast.error("Could not start Google sign-in. Please try again.");
    }
  }

  return (
    <div className={cn("grid gap-6 my-5 w-full", className)} {...props}>
      <button
        type="button"
        className={cn(
          buttonVariants({ variant: "outline" }),
          "h-12 w-full justify-center gap-3 px-4 text-base font-medium sm:h-12"
        )}
        onClick={() => {
          setIsGitHubLoading(true);
          window.location.href = startGithubLoginFlow();
        }}
        disabled={isGitHubLoading || isGoogleLoading}
      >
        {isGitHubLoading ? (
          <Icons.spinner className="size-5 animate-spin" />
        ) : (
          <Icons.gitHub className="size-5" />
        )}
        Github
      </button>
      {googleEnabled && (
        <button
          type="button"
          className={cn(
            buttonVariants({ variant: "outline" }),
            "h-12 w-full justify-center gap-3 px-4 text-base font-medium sm:h-12"
          )}
          onClick={() => void signInWithGoogle()}
          disabled={isGitHubLoading || isGoogleLoading}
        >
          {isGoogleLoading ? (
            <Icons.spinner className="size-5 animate-spin" />
          ) : (
            <img
              src="/google-sign-in.png"
              alt=""
              width={20}
              height={20}
              className="size-5 object-contain"
            />
          )}
          Sign in with Google
        </button>
      )}
    </div>
  );
}
