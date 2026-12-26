import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_public/privacy")({
  head: () => ({ meta: [{ title: "Privacy Policy | Wakana" }] }),
  component: PrivacyPage,
});

function PrivacyPage() {
  return (
    <article className="mx-auto w-full max-w-3xl space-y-8 py-10 leading-7 sm:py-16 [&_h2]:mb-2 [&_h2]:text-xl [&_h2]:font-semibold">
      <header>
        <h1 className="mb-4 text-4xl font-semibold tracking-tight">
          Privacy Policy
        </h1>
        <p>
          This policy describes how the hosted Wakana service at wakana.io
          handles information. If you use a self-hosted instance, ask its
          operator how that instance handles your information.
        </p>
      </header>

      <section>
        <h2>Information Wakana receives</h2>
        <p>
          Wakana receives account information such as your email address and
          profile settings. Connected editors and other tools send activity
          events, called heartbeats, that can include timestamps, project names,
          file names or paths, branches, languages, editors, operating systems,
          and device names. Your integration settings affect which fields are
          sent. The service also receives technical request information, such as
          IP addresses, to operate and troubleshoot the service.
        </p>
      </section>

      <section>
        <h2>How Wakana uses this information</h2>
        <p>
          Wakana uses account and activity information to sign you in, track
          time, generate reports, and provide the integrations and sharing
          features you enable. It uses service records to investigate errors and
          protect accounts. Cookies and browser storage support sign-in and
          remember interface preferences.
        </p>
      </section>

      <section>
        <h2>Sharing and integrations</h2>
        <p>
          Depending on your sharing settings, others may be able to see your
          public profile, selected activity statistics, or leaderboard entries.
          Review your settings before sharing work activity. If you connect a
          third-party integration or relay activity to another service, its
          operator handles information it receives under its own policies.
          Service providers may process information to deliver hosting and
          email. Wakana may disclose information where required by law.
        </p>
      </section>

      <section>
        <h2>Retention and your choices</h2>
        <p>
          Activity history is subject to the retention settings of the instance
          you use. You can review your account and sharing settings in Wakana
          and control future activity collection in your editor or integration.
          For questions about retention or to request access, correction, or
          deletion of your hosted account information, email{" "}
          <a className="underline" href="mailto:support@wakana.io">
            support@wakana.io
          </a>
          . Depending on where you live, you may also have the right to contact
          your data protection authority.
        </p>
      </section>
    </article>
  );
}
