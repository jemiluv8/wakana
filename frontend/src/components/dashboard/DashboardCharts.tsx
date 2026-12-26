import { makePieChartDataFromRawApiResponse } from "~/lib/utils";
import { SummariesApiResponse } from "~/types";

import { ActivityCategoriesChart } from "../charts/ActivityCategoriesChart";
import { WBarChart } from "../charts/WBarChart";
import { WeekdaysBarChart } from "../charts/WeekdaysBarChart";

interface DashboardChartsProps {
  searchParams: Record<string, any>;
  data: SummariesApiResponse;
}

export function DashboardCharts({ data }: DashboardChartsProps) {
  return (
    <div className="space-y-3 sm:space-y-4">
      <div className="charts-grid">
        <div className="chart-box">
          <WBarChart
            innerRadius={34.45}
            title="Editors"
            colorNamespace="editors"
            defaultOrientation="vertical"
            data={makePieChartDataFromRawApiResponse(data.data, "editors")}
            durationSubtitle="Editors used over the "
          />
        </div>
        <div className="chart-box">
          <WBarChart
            innerRadius={34.45}
            title="Languages"
            data={makePieChartDataFromRawApiResponse(data.data, "languages")}
            defaultOrientation="vertical"
            colorNamespace="languages"
            durationSubtitle="Languages used over the "
          />
        </div>
      </div>
      <div className="charts-grid">
        <div className="chart-box">
          <WBarChart
            title="Operating systems"
            data={makePieChartDataFromRawApiResponse(
              data.data,
              "operating_systems"
            )}
            defaultOrientation="horizontal"
            colorNamespace="operating_systems"
            durationSubtitle="Operating Systems used over the "
          />
        </div>
        <div className="chart-box">
          <WBarChart
            title="Machines"
            data={makePieChartDataFromRawApiResponse(data.data, "machines")}
            defaultOrientation="horizontal"
            colorNamespace="machines"
            durationSubtitle="Machines used over the "
          />
        </div>
      </div>
      <div className="charts-grid">
        <div className="chart-box">
          <ActivityCategoriesChart data={data.data} />
        </div>
        <div className="chart-box">
          <WeekdaysBarChart data={data.data} />
        </div>
      </div>
    </div>
  );
}
