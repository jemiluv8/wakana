import { useQuery } from "@tanstack/react-query";

import { apiFetch } from "~/lib/api";
import { useAuth } from "~/lib/providers/auth-provider";
import type { SummariesApiResponse } from "~/types";

export function CurrentWorkTime() {
  const { user, token } = useAuth();
  const { data } = useQuery({
    queryKey: ["current-work-time", user?.id],
    enabled: Boolean(user && token),
    queryFn: () =>
      apiFetch<SummariesApiResponse>(
        "/v1/users/current/summaries?range=today&include_latest_machine=true"
      ),
    refetchInterval: 20_000,
  });

  const latestMachine = data?.latest_machine;
  const machine = [latestMachine?.name, latestMachine?.operating_system]
    .map((part) => part?.trim())
    .filter((part) => part && part.toLowerCase() !== "unknown")
    .join(" · ");
  const todaysCodingTime = data?.cumulative_total.text ?? "- hrs - mins";

  return (
    <div
      className="ml-auto flex min-h-8 min-w-0 items-center gap-2 rounded-lg border bg-card px-2.5 font-mono text-xs font-medium text-card-foreground md:min-h-9 md:gap-3 md:px-3 md:text-sm"
      title={machine || undefined}
    >
      {machine && (
        <span className="hidden truncate text-muted-foreground md:block">
          {machine}
        </span>
      )}
      <span className="flex shrink-0 items-center gap-1.5 whitespace-nowrap md:gap-2">
        <span
          aria-hidden="true"
          className="slow-pulse size-1.5 rounded-full bg-red-500"
        />
        {todaysCodingTime}
      </span>
    </div>
  );
}
