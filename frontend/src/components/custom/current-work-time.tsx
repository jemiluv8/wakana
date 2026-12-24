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
        "/v1/users/current/summaries?range=today&include_latest_machine=true",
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
    <div className="ml-auto flex min-h-9 min-w-0 max-w-full items-center gap-3 rounded-lg border bg-card px-3 font-mono text-sm font-medium text-card-foreground shadow-sm">
      {machine && (
        <span className="truncate text-muted-foreground" title={machine}>
          {machine}
        </span>
      )}
      <span className="flex shrink-0 items-center gap-2 whitespace-nowrap">
        <span
          aria-hidden="true"
          className="slow-pulse size-1.5 rounded-full bg-red-500"
        />
        {todaysCodingTime}
      </span>
    </div>
  );
}
