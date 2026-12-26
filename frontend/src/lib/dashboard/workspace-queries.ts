import { queryOptions } from "@tanstack/react-query";
import { isNotFound, isRedirect } from "@tanstack/react-router";

import {
  type DailyLineChangesRange,
  getDailyLineChanges,
} from "./insights.functions";
import {
  getDashboardSummaries,
  getProjectLanguages,
} from "./summaries.functions";
import {
  getClients,
  getInvoice,
  getInvoices,
  getProjects,
} from "./workspace.functions";

const queryDefaults = {
  staleTime: 10 * 60 * 1000,
  retry: (failureCount: number, error: Error) =>
    typeof window !== "undefined" &&
    !isRedirect(error) &&
    !isNotFound(error) &&
    failureCount < 3,
};

export const summariesQueryOptions = (range: {
  start: string;
  end: string;
  project?: string;
}) =>
  queryOptions({
    ...queryDefaults,
    queryKey: ["dashboard", "summaries", range],
    queryFn: ({ signal }) => getDashboardSummaries({ data: range, signal }),
    refetchInterval: queryDefaults.staleTime,
  });

export const projectsQueryOptions = (q = "") =>
  queryOptions({
    ...queryDefaults,
    queryKey: ["dashboard", "projects", q],
    queryFn: ({ signal }) => getProjects({ data: { q }, signal }),
  });

export const dailyLineChangesQueryOptions = (range: DailyLineChangesRange) =>
  queryOptions({
    ...queryDefaults,
    queryKey: ["dashboard", "line-changes", range],
    queryFn: ({ signal }) => getDailyLineChanges({ data: range, signal }),
    refetchInterval: queryDefaults.staleTime,
  });

export const projectLanguagesQueryOptions = (range: {
  start: string;
  end: string;
  project: string;
}) =>
  queryOptions({
    ...queryDefaults,
    queryKey: ["dashboard", "project-languages", range],
    queryFn: ({ signal }) => getProjectLanguages({ data: range, signal }),
  });

export const clientsQueryOptions = queryOptions({
  ...queryDefaults,
  queryKey: ["dashboard", "clients"],
  queryFn: ({ signal }) => getClients({ signal }),
});

export const invoicesQueryOptions = queryOptions({
  ...queryDefaults,
  queryKey: ["dashboard", "invoices"],
  queryFn: ({ signal }) => getInvoices({ signal }),
});

export const invoiceQueryOptions = (id: string) =>
  queryOptions({
    ...queryDefaults,
    queryKey: ["dashboard", "invoice", id],
    queryFn: ({ signal }) => getInvoice({ data: { id }, signal }),
  });
