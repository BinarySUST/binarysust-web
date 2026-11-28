import { createFileRoute } from "@tanstack/react-router";
import { PosterPage } from "~/features/membership/dashboard/PosterPage";

// The printable /join poster. Client-only like the rest of /dashboard (served by _shell.html), but outside the
// dashboard layout (the trailing `_`), so it prints without the sidebar and opens without signing in or the API.
export const Route = createFileRoute("/dashboard_/applications/poster")({
  ssr: false,
  head: () => ({ meta: [{ title: "Join poster | Binary SUST" }, { name: "robots", content: "noindex" }] }),
  component: PosterPage,
});
