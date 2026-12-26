import { SummariesApiResponse } from "~/types";

import { DailyCodingSummaryOverTime } from "../charts/DailyCodingSummaryOverTime";
import { WGaugeChart } from "../charts/WGaugeChart";
import DeveloperActivityChart from "../custom/developer-activity-chart-v2";

interface DashboardTopChartsProps {
  searchParams: Record<string, any>;
  data: SummariesApiResponse;
}

export function DashboardTopCharts({ data }: DashboardTopChartsProps) {
  return (
    <section className="charts-grid-top">
      <div className="chart-box min-h-52">
        <h2 className="chart-box-title">Daily activity</h2>
        <DailyCodingSummaryOverTime data={data.data} />
      </div>
      <div className="chart-box min-h-52">
        <DeveloperActivityChart
          writePercentage={data.write_percentage}
          totalSeconds={+data.cumulative_total.seconds}
        />
      </div>
      <div className="chart-box">
        <WGaugeChart data={data.data} dailyAverage={data.daily_average} />
      </div>
    </section>
  );
}
