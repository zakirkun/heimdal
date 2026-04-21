import Link from "next/link";
import { ThemeToggle } from "@/components/theme-toggle";

export default function LandingPage() {
  return (
    <main className="relative min-h-screen overflow-hidden">
      <div className="pointer-events-none absolute inset-0 -z-10">
        <div className="absolute left-1/2 top-0 h-[36rem] w-[36rem] -translate-x-1/2 -translate-y-1/3 rounded-full bg-primary/20 blur-3xl" />
        <div className="absolute bottom-0 right-0 h-[28rem] w-[28rem] translate-x-1/3 translate-y-1/3 rounded-full bg-destructive/10 blur-3xl" />
      </div>

      <header className="container flex items-center justify-between py-6">
        <div className="flex items-center gap-2">
          <div className="grid h-8 w-8 place-items-center rounded bg-primary text-primary-foreground font-bold">
            H
          </div>
          <span className="font-semibold tracking-tight">Heimdal</span>
          <span className="rounded bg-muted px-2 py-0.5 text-xs text-muted-foreground">
            v0.1.0 - Phase 0
          </span>
        </div>
        <div className="flex items-center gap-2">
          <ThemeToggle />
          <Link
            href="/login"
            className="rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90"
          >
            Sign in
          </Link>
        </div>
      </header>

      <section className="container flex min-h-[70vh] flex-col items-center justify-center gap-6 text-center">
        <h1 className="bg-gradient-to-br from-foreground via-foreground to-muted-foreground bg-clip-text text-5xl font-bold tracking-tight text-transparent md:text-7xl">
          The watchman at the Bifrost.
        </h1>
        <p className="max-w-2xl text-balance text-lg text-muted-foreground">
          Heimdal is a modern, self-hostable, privacy-first SIEM. It sees
          everything, raises the horn quickly, and is ready to act.
        </p>
        <div className="flex gap-3">
          <Link
            href="/login"
            className="rounded-md bg-primary px-5 py-3 text-sm font-medium text-primary-foreground hover:bg-primary/90"
          >
            Open dashboard
          </Link>
          <a
            href="https://github.com/anomalyco/heimdal"
            target="_blank"
            rel="noreferrer noopener"
            className="rounded-md border border-border bg-background px-5 py-3 text-sm font-medium hover:bg-accent"
          >
            View source
          </a>
        </div>
        <p className="text-xs text-muted-foreground">
          Phase 0 - scaffolding only. Do not use in production.
        </p>
      </section>
    </main>
  );
}
