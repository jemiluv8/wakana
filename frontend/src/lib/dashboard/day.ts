export function formatDayLabel(
  date: string,
  style: "full" | "compact" = "full"
) {
  return new Intl.DateTimeFormat("en-US", {
    timeZone: "UTC",
    weekday: style === "full" ? "short" : undefined,
    month: "short",
    day: "numeric",
    year: style === "full" ? "numeric" : undefined,
  }).format(new Date(`${date}T00:00:00Z`));
}

export function formatDayDuration(seconds: number) {
  const whole = Math.floor(seconds);
  const hours = Math.floor(whole / 3600);
  const minutes = Math.floor((whole % 3600) / 60);
  if (hours > 0) return `${hours}h ${minutes}m`;
  if (minutes > 0) return `${minutes}m ${whole % 60}s`;
  return `${whole}s`;
}

export function todayInTimezone(timezone?: string) {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone: timezone && timezone !== "Local" ? timezone : undefined,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts();
  const part = (type: Intl.DateTimeFormatPartTypes) =>
    parts.find((value) => value.type === type)?.value;
  return `${part("year")}-${part("month")}-${part("day")}`;
}
