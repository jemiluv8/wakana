import { createFileRoute } from "@tanstack/react-router";

import HowItWorks from "~/components/hero/how-it-works";

export const Route = createFileRoute("/_public/setup")({
  head: () => ({
    meta: [{ title: "Setup | Wakana" }],
  }),
  component: SetupPage,
});

function SetupPage() {
  return <HowItWorks apiUrl="https://wakana.io/api" />;
}
