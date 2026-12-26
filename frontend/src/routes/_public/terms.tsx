import { createFileRoute, Link } from "@tanstack/react-router";

export const Route = createFileRoute("/_public/terms")({
  head: () => ({ meta: [{ title: "Terms of Service | Wakana" }] }),
  component: TermsPage,
});

function TermsPage() {
  return (
    <article className="mx-auto w-full max-w-3xl space-y-8 py-10 leading-7 sm:py-16 [&_h2]:mb-2 [&_h2]:text-xl [&_h2]:font-semibold">
      <header>
        <h1 className="mb-4 text-4xl font-semibold tracking-tight">
          Terms of Service
        </h1>
        <p>
          These terms cover your use of the Wakana service hosted at wakana.io.
          The Wakana source code is available under the MIT License. That
          license governs your use, modification, and redistribution of the
          software, including when you host your own instance.
        </p>
        <a
          className="underline"
          href="https://github.com/jemiluv8/wakana/blob/main/LICENSE"
        >
          Read the open source license
        </a>
      </header>

      <section>
        <h2>Your account</h2>
        <p>
          Keep your sign-in credentials and API keys secure. Configure editor
          integrations and submit activity data only where you have permission
          to do so. You can choose what your integrations send and whether to
          enable public sharing. Review shared links and profile settings before
          making work activity visible to others.
        </p>
      </section>

      <section>
        <h2>Acceptable use</h2>
        <p>
          Use the service lawfully and respect the privacy and rights of others.
          Do not access another person’s account or data without permission,
          upload malicious content, or interfere with the service. We may
          restrict access to address abuse, security incidents, or legal
          obligations.
        </p>
      </section>

      <section>
        <h2>Your data</h2>
        <p>
          You retain any rights you have in the data you submit. You authorize
          Wakana to process it to operate the features you use, including
          creating reports and sharing activity you choose to make public. The{" "}
          <Link className="underline" to="/privacy">
            Privacy Policy
          </Link>{" "}
          explains how the hosted service handles that information.
        </p>
      </section>

      <section>
        <h2>Availability and changes</h2>
        <p>
          Features may change or become unavailable. Activity reports depend on
          the data received from your integrations and can be incomplete.
          Consider keeping a copy of records you rely on. Any changes to these
          terms will be posted on this page.
        </p>
      </section>

      <section>
        <h2>Contact</h2>
        <p>
          Email{" "}
          <a className="underline" href="mailto:support@wakana.io">
            support@wakana.io
          </a>{" "}
          for questions about these terms or help with your account.
        </p>
      </section>
    </article>
  );
}
