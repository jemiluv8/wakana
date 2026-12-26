import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { formatDistance } from "date-fns";
import startCase from "lodash/startCase";
import truncate from "lodash/truncate";
import { useInView } from "react-intersection-observer";

import { Card, CardContent, CardHeader } from "~/components/ui/card";
import { projectLanguagesQueryOptions } from "~/lib/dashboard/workspace-queries";

import { ProjectTimeImage } from "./project-time-image";

interface ProjectData {
  id: string;
  name: string;
  last_heartbeat_at: string;
  human_readable_last_heartbeat_at: string;
  urlencoded_name: string;
  created_at: string;
}

export default function ProjectListCard({
  project,
  asOf,
  summaryRange,
}: {
  project: ProjectData;
  asOf: number;
  summaryRange: { start: string; end: string };
}) {
  // Calculate last updated time
  const lastUpdatedAt = formatDistance(
    new Date(project.last_heartbeat_at),
    asOf,
    { addSuffix: true }
  );

  // Calculate project age
  const projectAge = formatDistance(new Date(project.created_at), asOf);

  const getProjectColor = (name: string) => {
    let hash = 0;
    for (let i = 0; i < name.length; i++) {
      hash = name.charCodeAt(i) + ((hash << 5) - hash);
    }

    return `hsl(${hash % 360} 30% 34%)`;
  };

  // Get initials from project name
  const getProjectInitials = (name: string) => {
    return name
      .split("-")
      .map((word) => word[0]?.toUpperCase() || "")
      .join("")
      .substring(0, 2);
  };

  const displayName = startCase(truncate(project.name, { length: 20 }));
  const { ref, inView } = useInView({
    triggerOnce: true,
    fallbackInView: true,
  });
  const languages = useQuery({
    ...projectLanguagesQueryOptions({ ...summaryRange, project: project.name }),
    enabled: inView,
  });

  return (
    <Link
      ref={ref}
      to="/projects/$id"
      params={{ id: project.id }}
      className="block w-full border-border"
    >
      <Card className="w-full overflow-hidden rounded-[6px] border-border/80 p-3 shadow-sm duration-300 ease-in-out hover:border-white/15 hover:bg-white/4 sm:p-4">
        <CardHeader className="pb-3">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
            <div className="flex min-w-0 items-start gap-3">
              <div
                className="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-full font-semibold text-white"
                style={{ backgroundColor: getProjectColor(project.name) }}
              >
                {getProjectInitials(project.name)}
              </div>
              <div className="min-w-0">
                <h3
                  className="truncate text-lg font-semibold tracking-tight sm:text-xl"
                  title={startCase(project.name)}
                >
                  {displayName}
                </h3>
                <p className="text-sm text-muted-foreground">
                  Created {projectAge} ago
                </p>
              </div>
            </div>
            <div className="flex justify-start sm:justify-end">
              <ProjectTimeImage project={project} />
            </div>
          </div>
        </CardHeader>
        <CardContent className="pb-1">
          <div className="space-y-3">
            <div className="flex flex-col gap-1 text-sm sm:flex-row sm:items-center sm:justify-between">
              <span className="text-muted-foreground">Languages</span>
              <span className="text-foreground">
                {languages.data?.length
                  ? languages.data.slice(0, 3).join(", ")
                  : languages.isSuccess
                    ? "No languages detected"
                    : languages.isError
                      ? "Languages unavailable"
                      : "Loading languages…"}
              </span>
            </div>
            <div className="flex flex-col gap-1 text-sm sm:flex-row sm:items-center sm:justify-between">
              <span className="text-muted-foreground">Last updated at</span>
              <span className="text-foreground">{lastUpdatedAt}</span>
            </div>
          </div>
        </CardContent>
      </Card>
    </Link>
  );
}
