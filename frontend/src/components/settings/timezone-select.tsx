import type { ComponentProps } from "react";

export function TimezoneSelect({
  value,
  ...props
}: Omit<ComponentProps<"select">, "defaultValue" | "value"> & {
  value: string;
}) {
  const zones = Intl.supportedValuesOf("timeZone");
  return (
    <select
      {...props}
      name="timezone"
      value={value}
      className="h-9 min-w-0 flex-1 truncate rounded-md border border-input bg-background px-3 text-sm disabled:opacity-60 focus-visible:outline-2 focus-visible:outline-ring"
      required
    >
      <option value="UTC">UTC</option>
      {value !== "UTC" && !zones.includes(value) && (
        <option value={value} disabled={value === ""}>
          {value || "Select a time zone"}
        </option>
      )}
      {zones
        .filter((zone) => zone !== "UTC")
        .map((zone) => (
          <option key={zone} value={zone}>
            {zone}
          </option>
        ))}
    </select>
  );
}
