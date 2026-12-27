import { useQuery } from "@tanstack/react-query";
import { useLocation } from "@tanstack/react-router";
import { Building2, ChevronDown } from "lucide-react";

import { listOrganizations } from "~/lib/organizations.functions";
import { useAuth } from "~/lib/providers/auth-provider";

export function OrganizationSwitcher() {
  const { user } = useAuth();
  const location = useLocation({
    select: ({ pathname, search }) => ({ pathname, search }),
  });
  const { data } = useQuery({
    queryKey: ["organizations", user?.id],
    enabled: Boolean(user),
    queryFn: () => listOrganizations(),
    staleTime: 30000,
    retry: false,
  });
  const selected =
    location.pathname === "/dashboard"
      ? ((location.search as { organization?: string }).organization ?? "")
      : "";
  if (!data?.length) return null;
  return (
    <label className="relative flex h-8 shrink-0 items-center gap-1.5 rounded-lg border bg-card px-2 text-xs font-medium focus-within:ring-2 md:h-9 md:text-sm">
      <Building2 className="size-4" />
      <span className="hidden max-w-32 truncate sm:block">
        {data.find((org) => org.slug === selected)?.name ?? "Personal"}
      </span>
      <ChevronDown className="size-3" />
      <select
        aria-label="Dashboard workspace"
        className="absolute inset-0 w-full cursor-pointer opacity-0"
        value={selected}
        onChange={(event) => {
          const params = new URLSearchParams(
            location.pathname === "/dashboard" ? window.location.search : ""
          );
          if (event.target.value) {
            params.set("organization", event.target.value);
          } else {
            params.delete("organization");
          }
          const query = params.toString();
          window.location.assign(`/dashboard${query ? `?${query}` : ""}`);
        }}
      >
        <option value="">Personal</option>
        {data.map((org) => (
          <option key={org.id} value={org.slug}>
            {org.name}
          </option>
        ))}
      </select>
    </label>
  );
}
