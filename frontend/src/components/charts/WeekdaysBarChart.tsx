import {
  Bar,
  BarChart,
  ResponsiveContainer,
  Tooltip as RechartsTooltip,
  XAxis,
} from "recharts";

import { categoryColor } from "~/lib/constants";
import { makeCategorySummaryDataForWeekdays } from "~/lib/utils";
import { SummariesResponse } from "~/types";

import { EmptyChartWrapper } from "./EmptyChartWrapper";
import { StackedTooltipContent } from "./StackedTooltipContent";
import { X_AXIS_STYLE } from "./utils";

export interface iProps {
  data: SummariesResponse[];
  durationSubtitle?: string;
}

export function WeekdaysBarChartComponent({ data }: iProps) {
  const [groupedSummaryData, categoryData] =
    makeCategorySummaryDataForWeekdays(data);
  return (
    <>
      <h2 className="chart-box-title">Weekdays</h2>
      <ResponsiveContainer width="100%" height={233}>
        <BarChart data={groupedSummaryData}>
          <XAxis
            dataKey="name"
            tickFormatter={(day: string) => day.slice(0, 3)}
            interval={0}
            stroke="#888888"
            fontSize={12}
            tickLine={false}
            axisLine={false}
            style={X_AXIS_STYLE}
          />
          <RechartsTooltip
            content={StackedTooltipContent as any}
            cursor={false}
          />
          {Object.keys(categoryData).map((category, index) => (
            <Bar
              key={index + category}
              dataKey={category}
              fill={categoryColor(category)}
              stackId="weekdays_summary"
              radius={
                index === Object.keys(categoryData).length - 1
                  ? [4, 4, 0, 0]
                  : [0, 0, 0, 0]
              }
              width={56}
            />
          ))}
        </BarChart>
      </ResponsiveContainer>
    </>
  );
}

export function WeekdaysBarChart({ data }: iProps) {
  const totalSeconds = data
    .map((d) => d.grand_total.total_seconds || 0)
    .reduce((a, b) => a + b, 0);
  return (
    <EmptyChartWrapper hasData={totalSeconds > 0}>
      <WeekdaysBarChartComponent data={data} />
    </EmptyChartWrapper>
  );
}
