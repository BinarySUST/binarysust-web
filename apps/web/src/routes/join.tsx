import { createFileRoute } from "@tanstack/react-router";
import { seo } from "~/lib/seo";
import { JoinPage } from "~/features/membership/components/JoinPage";

// Pre-rendered as a shell; whether the form shows comes from the live Membership Drive status.
export const Route = createFileRoute("/join")({
  head: () =>
    seo({
      title: "Join",
      description: "Apply to become a member of Binary SUST while a Membership Drive is open.",
      path: "/join",
    }),
  component: JoinPage,
});
