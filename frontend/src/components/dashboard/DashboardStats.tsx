// import DashboardStatsSummary from "@/components/dashboard-stats-summary";
// import { SummariesApiResponse } from "@/lib/types";

import { SummariesApiResponse } from "~/types";

import DashboardStatsSummary from "../custom/dashboard-stats-summary";

interface DashboardStatsProps {
  searchParams: Record<string, any>;
  data: SummariesApiResponse;
  baseUrl?: string;
  timeZone?: string;
  dayBaseUrl?: string;
}

export function DashboardStats({
  searchParams,
  data,
  baseUrl,
  timeZone,
  dayBaseUrl,
}: DashboardStatsProps) {
  return (
    <DashboardStatsSummary
      searchParams={searchParams}
      data={data}
      baseUrl={baseUrl}
      timeZone={timeZone}
      dayBaseUrl={dayBaseUrl}
    />
  );
}
