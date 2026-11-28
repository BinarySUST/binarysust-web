import { renderToString } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { status } from "../fixtures";
import { JoinView, type Outcome } from "./JoinView";

const render = (s: Parameters<typeof JoinView>[0]["status"], outcome: Outcome = null) =>
  renderToString(<JoinView status={s} outcome={outcome} onOutcome={() => {}} retry={() => {}} />)
    .replace(/<!-- -->/g, "")
    .replace(/&#x27;/g, "'");

describe("/join", () => {
  it("waits for the live status before showing anything else", () => {
    const html = render(undefined);
    expect(html).toContain("Checking whether applications are open");
    expect(html).not.toContain("<form");
  });

  it("says registration is closed when no drive is open", () => {
    const html = render(status.closed);
    expect(html).toContain("Registration is closed");
    expect(html).not.toContain("<form");
  });

  it("shows the form, labelled with the drive, while a drive is open", () => {
    const html = render(status.open);
    expect(html).toContain("<form");
    expect(html).toContain("2026-27 intake");
    // The option lists come from the live status, not from the build.
    expect(html).toContain("Computer Science and Engineering");
    expect(html).toContain("2025-26");
    expect(html).toContain("Competitive programming");
    expect(html).toContain("AB-");
  });

  it("groups the departments by school", () => {
    const html = render(status.open);
    const group = (school: string) => html.search(new RegExp(`<optgroup[^>]* label="${school}"`));
    const applied = group("Applied Sciences and Technology");
    const physical = group("Physical Sciences");
    expect(applied).toBeGreaterThan(-1);
    expect(physical).toBeGreaterThan(applied);
    expect(html.indexOf("Electrical and Electronic Engineering")).toBeGreaterThan(applied);
    expect(html.indexOf("Electrical and Electronic Engineering")).toBeLessThan(physical);
    expect(html.indexOf(">Physics<")).toBeGreaterThan(physical);
  });

  it("confirms a submitted application", () => {
    const html = render(status.open, "submitted");
    expect(html).toContain("Application received");
    expect(html).not.toContain("<form");
  });

  it("tells an Applicant who already applied that the first application counts", () => {
    const html = render(status.open, "already_applied");
    expect(html).toContain("You have already applied");
    expect(html).not.toContain("<form");
  });

  it("shows the closed state when the drive closed while the form was open", () => {
    expect(render(status.open, "closed")).toContain("Registration is closed");
  });

  it("offers a retry when the API cannot be reached", () => {
    const html = render(null);
    expect(html).toContain("Try again");
    expect(html).not.toContain("<form");
  });
});
