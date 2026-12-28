import { createFileRoute, Link } from "@tanstack/react-router";

import { MainLayout } from "~/components/layouts/main-layout";
import { posts } from "~/lib/blog";
import { seo } from "~/utils/seo";

export const Route = createFileRoute("/blog/")({
  head: () => ({
    meta: seo({
      title: "Blog | Wakana",
      description:
        "Guides and notes on tracking and understanding your coding activity with Wakana.",
    }),
  }),
  component: BlogIndex,
});

function BlogIndex() {
  return (
    <MainLayout>
      <section className="mx-auto w-full max-w-4xl py-10 md:py-16">
        <header className="mb-12 md:mb-16">
          <h1 className="text-5xl font-semibold tracking-tight sm:text-7xl">
            Wakana Blog
          </h1>
          <p className="mt-5 max-w-xl text-lg leading-relaxed text-muted-foreground">
            One small voice
          </p>
        </header>

        {posts.length === 0 ? (
          <p className="text-muted-foreground">No posts yet.</p>
        ) : (
          <ul className="divide-y divide-border">
            {posts.map((post) => (
              <li key={post.slug} className="py-2 first:pt-0 last:pb-0">
                <h2 className="text-2xl font-semibold tracking-tight">
                  <Link
                    to="/blog/$slug"
                    params={{ slug: post.slug }}
                    className="underline"
                  >
                    {post.title}
                  </Link>
                </h2>
              </li>
            ))}
          </ul>
        )}
      </section>
    </MainLayout>
  );
}
