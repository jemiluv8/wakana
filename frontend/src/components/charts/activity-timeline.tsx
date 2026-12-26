import { formatDayDuration, formatDayLabel } from "~/lib/dashboard/day";

export type ActivityDay = { date: string; seconds: number };

type ActivityTimelineProps = {
  days: { date: string; value: number }[];
  label: string;
  emptyMessage: string;
  colorClass?: string;
  maximum?: number;
  formatValue?: (value: number) => string;
};

export function ActivityTimeline({
  days,
  label,
  emptyMessage,
  colorClass = "bg-primary",
  maximum,
  formatValue = formatDayDuration,
}: ActivityTimelineProps) {
  const first = days[0];
  const peak = Math.max(0, ...days.map(({ value }) => value));
  if (!first || !peak) {
    return <p className="text-sm text-muted-foreground">{emptyMessage}</p>;
  }

  const scale = maximum ?? peak;
  const firstWeekday =
    (new Date(`${first.date}T00:00:00Z`).getUTCDay() + 6) % 7;
  return (
    <div className="overflow-x-auto pb-2">
      <ul
        aria-label={label}
        className="grid w-max auto-cols-[0.9rem] grid-flow-col grid-rows-7 gap-1"
      >
        {Array.from({ length: firstWeekday }, (_, index) => (
          <li key={index} aria-hidden="true" />
        ))}
        {days.map(({ date, value }) => {
          const dayLabel = `${formatDayLabel(date)}, ${formatValue(value)}`;
          return (
            <li
              key={date}
              title={dayLabel}
              aria-label={dayLabel}
              className="size-[0.9rem] rounded-sm bg-muted"
            >
              {value > 0 && (
                <div
                  className={`size-full rounded-sm ${colorClass}`}
                  style={{ opacity: 0.25 + (0.75 * value) / scale }}
                />
              )}
            </li>
          );
        })}
      </ul>
    </div>
  );
}
