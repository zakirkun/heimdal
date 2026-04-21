import Link from "next/link";
import { env } from "@/lib/env";

export const metadata = { title: "Sign in" };

export default function LoginPage() {
  // In Fase 0 this is a stub. The production flow initiates an OIDC
  // authorization code + PKCE handshake with Zitadel, verifies the
  // returned ID token with jose, and sets an encrypted session cookie.
  const authorizeURL = `${env.server.OIDC_ISSUER_URL}/oauth/v2/authorize`;

  return (
    <main className="container flex min-h-screen items-center justify-center">
      <div className="w-full max-w-sm rounded-lg border border-border bg-card p-6 shadow-lg">
        <h1 className="mb-2 text-2xl font-semibold">Sign in to Heimdal</h1>
        <p className="mb-6 text-sm text-muted-foreground">
          Authenticate with your organization&apos;s OIDC provider.
        </p>

        <a
          href={authorizeURL}
          className="flex w-full items-center justify-center rounded-md bg-primary px-4 py-2.5 text-sm font-medium text-primary-foreground hover:bg-primary/90"
        >
          Continue with Zitadel
        </a>

        <p className="mt-6 text-center text-xs text-muted-foreground">
          <Link href="/" className="hover:underline">
            Back to home
          </Link>
        </p>
      </div>
    </main>
  );
}
