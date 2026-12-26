import { useQuery } from "@tanstack/react-query";
import { Building2, ChevronDown } from "lucide-react";
import { useState } from "react";

import { listOrganizations } from "~/lib/organizations.functions";
import { useAuth } from "~/lib/providers/auth-provider";

export function OrganizationSwitcher() {
  const { user } = useAuth();
  const { data } = useQuery({
    queryKey: ["organizations", user?.id],
    enabled: Boolean(user),
    queryFn: () => listOrganizations(),
    staleTime: 30000,
    retry: false,
  });
  const [selected, select] = useState("");
  if (!data?.length) return null;
  return (
    <label className="relative flex h-8 shrink-0 items-center gap-1.5 rounded-lg border bg-card px-2 text-xs font-medium focus-within:ring-2 md:h-9 md:text-sm">
      <Building2 className="size-4" />
      <span className="hidden max-w-32 truncate sm:block">
        {data.find((org) => org.id === selected)?.name ?? "Personal"}
      </span>
      <ChevronDown className="size-3" />
      <select
        aria-label="Dashboard workspace"
        className="absolute inset-0 w-full cursor-pointer opacity-0"
        value={selected}
        onChange={(event) => select(event.target.value)}
      >
        <option value="">Personal</option>
        {data.map((org) => (
          <option key={org.id} value={org.id}>
            {org.name}
          </option>
        ))}
      </select>
    </label>
  );
}
