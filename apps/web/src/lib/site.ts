// Canonical origin for sitemap, RSS, OpenGraph and the /join poster's QR code. SITE_URL is read from the
// environment in Node (pre-render, scripts/slices.ts) and baked in by vite.config.ts for the browser bundle,
// where `process` does not exist (client-only pages such as the dashboard compute it there).
const configured =
  (typeof __SITE_URL__ !== "undefined" ? __SITE_URL__ : undefined) || (typeof process !== "undefined" ? process.env.SITE_URL : undefined);

export const SITE_URL = (configured || "https://www.binarysust.org").replace(/\/$/, "");
