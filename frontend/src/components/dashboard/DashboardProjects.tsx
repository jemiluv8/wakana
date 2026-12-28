import { Link } from "@tanstack/react-router";

import {
  convertSecondsToHoursAndMinutes,
  makePieChartDataFromRawApiResponse,
} from "~/lib/utils";
import { SummariesApiResponse } from "~/types";

import { ProjectCard } from "./ProjectCard";

interface DashboardProjectsProps {
  searchParams: Record<string, any>;
  data: SummariesApiResponse;
  readOnly?: boolean;
}

export function DashboardProjects({ data, readOnly }: DashboardProjectsProps) {
  const projects = makePieChartDataFromRawApiResponse(data.data, "projects");

  return (
    <section aria-labelledby="dashboard-projects">
      <div className="flex items-baseline gap-1 align-middle">
        <h2 id="dashboard-projects" className="mb-3 text-lg font-semibold">
          Projects
        </h2>
      </div>
      <div className="w-full">
        <div className="three-grid" id="projects">
          {projects.map((project: { key: string; total: number }) => (
            <ProjectCard
              key={project.key}
              title={project.key}
              readOnly={readOnly}
              duration={convertSecondsToHoursAndMinutes(project.total, true)}
            />
          ))}
          {projects.length === 0 && (
            <div className="project-wrapper">
              <a className="project-card">
                <div className="project-content">
                  <h3>No projects available yet</h3>
                  {!readOnly && (
                    <>
                      <p>
                        Check your plugin status to see if any of your plugins
                        have been detected.
                      </p>
                      <p className="mt-2 cursor-pointer">
                        You may also checkout{" "}
                        <Link to="/dashboard/setup" className="underline">
                          Installation Guide
                        </Link>
                      </p>
                    </>
                  )}
                </div>
              </a>
            </div>
          )}
        </div>
      </div>
    </section>
  );
}
