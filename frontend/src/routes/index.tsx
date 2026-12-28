import { createFileRoute } from "@tanstack/react-router";

import FeatureSection from "~/components/hero/features-section";
import { Hero } from "~/components/hero/hero";
import HowItWorks from "~/components/hero/how-it-works";
import { MainLayout } from "~/components/layouts/main-layout";

export const Route = createFileRoute("/")({
  head: () => ({
    meta: [
      {
        title: "Wakana | Coding activity for developers and teams",
      },
      {
        name: "description",
        content:
          "Track personal coding time and explore projects and contributor activity in your organization’s dashboard.",
      },
    ],
  }),
  component: HomePage,
});

function HomePage() {
  return (
    <MainLayout>
      <div className="flex flex-col justify-center items-center">
        <Hero />
        <FeatureSection />
        <HowItWorks />
      </div>
    </MainLayout>
  );
}
