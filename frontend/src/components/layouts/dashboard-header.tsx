import { useLocation } from "@tanstack/react-router";
import capitalize from "lodash/capitalize";

import { CurrentWorkTime } from "../custom/current-work-time";
import { OrganizationSwitcher } from "../custom/organization-switcher";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "../ui/breadcrumb";
import { Separator } from "../ui/separator";
import { SidebarTrigger } from "../ui/sidebar";

export function DashboardHeader({ pageTitle }: { pageTitle?: string }) {
  const pathname = useLocation({
    select: (location) => location.pathname,
  });
  const pathnameParts = pathname.split("/");
  const breadcrumbParts = pageTitle ? [] : pathnameParts.slice(1, -1);
  const currentPage = pathnameParts[pathnameParts.length - 1];
  const currentPageTitle =
    pageTitle ?? capitalize(currentPage.replace(/-/g, " "));

  return (
    <header className="flex min-h-14 shrink-0 items-center gap-2 border-b px-4 py-1.5 md:min-h-16 md:flex-wrap md:border-b-0 md:py-2">
      <div className="flex min-w-0 items-center gap-2">
        <SidebarTrigger className="-ml-2 size-11 md:-ml-1 md:size-7" />
        <Separator
          orientation="vertical"
          className="mr-2 hidden h-4 md:block"
        />
        <Breadcrumb className="min-w-0">
          <BreadcrumbList className="min-w-0 flex-nowrap">
            {breadcrumbParts.map((part, index) => {
              const href = `/${breadcrumbParts.slice(0, index + 1).join("/")}`;

              return (
                <div className="hidden items-center md:flex" key={href}>
                  <BreadcrumbItem>
                    <BreadcrumbLink href={href}>
                      {capitalize(part.replace(/-/g, " "))}
                    </BreadcrumbLink>
                  </BreadcrumbItem>
                  <BreadcrumbSeparator className="hidden md:block" />
                </div>
              );
            })}
            <BreadcrumbItem className="min-w-0 font-semibold">
              <BreadcrumbPage className="truncate" title={currentPageTitle}>
                {currentPageTitle}
              </BreadcrumbPage>
            </BreadcrumbItem>
          </BreadcrumbList>
        </Breadcrumb>
      </div>
      <div className="ml-auto flex min-w-0 items-center gap-2">
        <OrganizationSwitcher />
        <CurrentWorkTime />
      </div>
    </header>
  );
}
