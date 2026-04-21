// Heimdal shared ESLint config.
// Biome handles formatting + most lint; ESLint is kept for Next.js-specific
// rules that Biome does not yet cover.

export default {
  extends: ["next/core-web-vitals"],
  rules: {
    "@next/next/no-html-link-for-pages": "off",
  },
};
