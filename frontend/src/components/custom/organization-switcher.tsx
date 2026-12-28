import { useQuery } from "@tanstack/react-query";
import { useLocation, useMatch, useParams } from "@tanstack/react-router";
import { Building2, ChevronDown } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { toast } from "sonner";

import {
  listOrganizations,
  saveDashboardWorkspace,
} from "~/lib/organizations.functions";
import { useAuth } from "~/lib/providers/auth-provider";

export function OrganizationSwitcher() {
  const { user } = useAuth();
  const search = useLocation({
    select: (location) => location.search as { start?: string; end?: string },
  });
  const dashboard = useMatch({
    from: "/_dashboard/dashboard/",
    shouldThrow: false,
    select: (match) => match.loaderData,
  });
  const memberOrganizationId = useParams({
    strict: false,
    select: (params) => params.organizationId,
  });
  const [saving, setSaving] = useState(false);
  const restoredKey = useRef<string | null>(null);
  const { data } = useQuery({
    queryKey: ["organizations", user?.id],
    enabled: Boolean(user),
    queryFn: () => listOrganizations(),
    staleTime: 30000,
    retry: false,
  });
  const selected = memberOrganizationId
    ? (data?.find((org) => org.id === memberOrganizationId)?.slug ?? "")
    : (dashboard?.summary?.organization.slug ?? "");
  const storageKey = user ? `wakana:dashboard-workspace:${user.id}` : null;
  const canRestore =
    dashboard?.workspacePreference === null && !dashboard.summary;
  const { start, end } = search;

  useEffect(() => {
    if (
      !canRestore ||
      !storageKey ||
      !data ||
      restoredKey.current === storageKey
    )
      return;
    restoredKey.current = storageKey;
    let stored: string | null;
    try {
      stored = window.localStorage.getItem(storageKey);
    } catch {
      return;
    }
    if (!stored || !data.some((org) => org.slug === stored)) return;
    void saveDashboardWorkspace({ data: stored }).then(
      () => window.location.replace(dashboardUrl(stored, start, end)),
      () => toast.error("Could not restore your dashboard workspace.")
    );
  }, [canRestore, data, start, end, storageKey]);

  async function changeWorkspace(organization: string) {
    setSaving(true);
    try {
      await saveDashboardWorkspace({ data: organization });
    } catch {
      toast.error("Could not switch dashboard workspace.");
      setSaving(false);
      return;
    }
    try {
      if (storageKey) window.localStorage.setItem(storageKey, organization);
    } catch {
      // The session cookie still preserves the selection.
    }
    window.location.assign(dashboardUrl(organization, start, end));
  }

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
        disabled={saving}
        onChange={(event) => void changeWorkspace(event.target.value)}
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

function dashboardUrl(organization: string, start?: string, end?: string) {
  const params = new URLSearchParams();
  if (organization) params.set("organization", organization);
  if (start) params.set("start", start);
  if (end) params.set("end", end);
  const query = params.toString();
  return `/dashboard${query ? `?${query}` : ""}`;
}
