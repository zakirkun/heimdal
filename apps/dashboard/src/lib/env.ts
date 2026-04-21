import { z } from "zod";

const serverSchema = z.object({
  HEIMDAL_API_URL: z.string().url().default("http://localhost:8080"),
  OIDC_ISSUER_URL: z.string().url().default("http://localhost:8088"),
  OIDC_CLIENT_ID: z.string().default("heimdal-dashboard"),
  OIDC_CLIENT_SECRET: z.string().default(""),
  AUTH_SECRET: z.string().min(16).default("CHANGE_ME_LOCAL_DEV_ONLY_0123456789"),
});

const clientSchema = z.object({
  NEXT_PUBLIC_API_URL: z.string().url().default("http://localhost:8080"),
  NEXT_PUBLIC_DEFAULT_TENANT: z.string().default("default"),
});

export const env = {
  server: serverSchema.parse({
    HEIMDAL_API_URL: process.env.HEIMDAL_API_URL,
    OIDC_ISSUER_URL: process.env.OIDC_ISSUER_URL,
    OIDC_CLIENT_ID: process.env.OIDC_CLIENT_ID,
    OIDC_CLIENT_SECRET: process.env.OIDC_CLIENT_SECRET,
    AUTH_SECRET: process.env.AUTH_SECRET,
  }),
  client: clientSchema.parse({
    NEXT_PUBLIC_API_URL: process.env.NEXT_PUBLIC_API_URL,
    NEXT_PUBLIC_DEFAULT_TENANT: process.env.NEXT_PUBLIC_DEFAULT_TENANT,
  }),
};
