import { Link } from "@tanstack/react-router";
import {
  Building2,
  ChartNoAxesCombined,
  FolderGit2,
  Info,
  LayoutDashboardIcon,
  Quote,
  Receipt,
  Settings2,
  SquareActivity,
  Trophy,
  UsersIcon,
} from "lucide-react";

import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from "../ui/sidebar";
import { AppSidebarLogo } from "./app-sidebar-logo";
import { NavUser } from "./nav-user";

const SIMPLE_MENU_ITEMS = [
  {
    title: "FAQ",
    url: "/dashboard/faqs",
    icon: Quote,
  },
  {
    title: "About",
    url: "/dashboard/about",
    icon: Info,
  },
  {
    title: "Leaderboards",
    url: "/dashboard/leaderboards",
    icon: Trophy,
  },
  {
    title: "Plugin Status",
    url: "/dashboard/plugins/status",
    icon: SquareActivity,
  },
  {
    title: "Setup Guide",
    url: "/dashboard/setup",
    icon: Settings2,
  },
];

export const MAIN_MENU_ITEMS = [
  {
    group: "Dashboard",
    children: [
      {
        title: "Dashboard",
        url: "/dashboard",
        icon: LayoutDashboardIcon,
      },
      {
        title: "Projects",
        url: "/projects",
        icon: FolderGit2,
      },
      {
        title: "Insights",
        url: "/insights",
        icon: ChartNoAxesCombined,
      },
      {
        title: "Organizations",
        url: "/settings/organizations",
        icon: Building2,
      },
    ],
  },
  {
    group: "Freelance",
    children: [
      {
        title: "Clients",
        url: "/dashboard/clients",
        icon: UsersIcon,
      },
      {
        title: "Invoices",
        url: "/dashboard/invoices",
        icon: Receipt,
      },
    ],
  },
  {
    group: "Miscellaneous",
    children: SIMPLE_MENU_ITEMS,
  },
];

export function AppSidebar() {
  return (
    <Sidebar collapsible="icon" variant="inset">
      <SidebarContent>
        <AppSidebarLogo />
        <div className="flex h-screen flex-col">
          {MAIN_MENU_ITEMS.map((item) => (
            <SidebarGroup key={item.group}>
              <SidebarGroupLabel>{item.group}</SidebarGroupLabel>
              <SidebarGroupContent>
                <SidebarMenu>
                  {item.children.map((item) => (
                    <SidebarMenuItem key={item.title}>
                      <SidebarMenuButton
                        asChild
                        // isActive={sidebarActive(item)}
                        // @todo: move this to client component and implement isActive
                      >
                        <Link to={item.url}>
                          <item.icon />
                          <span>{item.title}</span>
                        </Link>
                      </SidebarMenuButton>
                    </SidebarMenuItem>
                  ))}
                </SidebarMenu>
              </SidebarGroupContent>
            </SidebarGroup>
          ))}
        </div>
      </SidebarContent>
      <SidebarFooter>
        <NavUser />
      </SidebarFooter>
    </Sidebar>
  );
}
