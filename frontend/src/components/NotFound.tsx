import { Link } from "@tanstack/react-router";
import { ArrowLeft, FileSearch, Home } from "lucide-react";
import type { ReactNode } from "react";

import { Button } from "~/components/ui/button";

export function NotFound({ children }: { children?: ReactNode }) {
  return (
    <div className="grid min-h-[60vh] place-items-center px-4 py-12">
      <section className="w-full max-w-md rounded-2xl border bg-card p-6 text-center text-card-foreground shadow-sm sm:p-10">
        <div className="mx-auto mb-5 grid size-14 place-items-center rounded-2xl bg-muted text-muted-foreground">
          <FileSearch className="size-7" aria-hidden="true" />
        </div>
        <p className="text-sm font-medium text-muted-foreground">Error 404</p>
        <h1 className="mt-2 text-2xl font-semibold tracking-tight">
          Page not found
        </h1>
        <div className="mt-3 text-sm leading-6 text-muted-foreground">
          {children ?? (
            <p>The page you’re looking for may have moved or been removed.</p>
          )}
        </div>
        <div className="mt-7 flex flex-col-reverse justify-center gap-3 sm:flex-row">
          <Button
            type="button"
            variant="outline"
            size="lg"
            onClick={() => window.history.back()}
          >
            <ArrowLeft aria-hidden="true" />
            Go back
          </Button>
          <Button asChild size="lg">
            <Link to="/">
              <Home aria-hidden="true" />
              Go to homepage
            </Link>
          </Button>
        </div>
      </section>
    </div>
  );
}
