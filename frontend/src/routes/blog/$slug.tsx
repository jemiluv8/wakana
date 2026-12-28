import "~/styles/blog.css";

import { createFileRoute, Link, notFound } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";

import { MainLayout } from "~/components/layouts/main-layout";
import { formatPostDate, posts } from "~/lib/blog";
import { seo } from "~/utils/seo";

export const Route = createFileRoute("/blog/$slug")({
  loader: ({ params }) => {
    const post = posts.find(({ slug }) => slug === params.slug);
    if (!post) throw notFound();
    return post;
  },
  head: ({ loaderData }) => {
    if (!loaderData) return {};

    return {
      meta: seo({
        title: `${loaderData.title} | Wakana Blog`,
        description: loaderData.description,
      }),
    };
  },
  component: BlogPost,
  notFoundComponent: BlogPostNotFound,
});

function BlogBackLink() {
  return (
    <Link
      to="/blog"
      className="inline-flex items-center gap-2 text-sm text-muted-foreground hover:text-foreground hover:underline"
    >
      <ArrowLeft aria-hidden="true" className="size-4" />
      All posts
    </Link>
  );
}

function BlogPost() {
  const post = Route.useLoaderData();

  return (
    <MainLayout>
      <article className="mx-auto w-full max-w-3xl py-10 md:py-16">
        <BlogBackLink />
        <header className="mt-8 space-y-4 border-b border-border pb-8">
          <div className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
            <span>{post.category}</span>
            <time dateTime={post.date}>{formatPostDate(post.date)}</time>
          </div>
          <h1 className="text-4xl font-semibold tracking-tight sm:text-5xl">
            {post.title}
          </h1>
          <p className="text-lg leading-relaxed text-muted-foreground">
            {post.description}
          </p>
        </header>
        <div className="blog-prose mt-8">
          <Markdown
            skipHtml
            remarkPlugins={[remarkGfm]}
            components={{
              table: ({ children }) => (
                <div className="overflow-x-auto">
                  <table>{children}</table>
                </div>
              ),
            }}
          >
            {post.body}
          </Markdown>
        </div>
      </article>
    </MainLayout>
  );
}

function BlogPostNotFound() {
  return (
    <MainLayout>
      <div className="mx-auto w-full max-w-3xl py-16">
        <BlogBackLink />
        <h1 className="mt-8 text-4xl font-semibold tracking-tight">
          Post not found
        </h1>
      </div>
    </MainLayout>
  );
}
