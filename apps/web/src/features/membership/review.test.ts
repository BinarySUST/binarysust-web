import { describe, expect, it } from "vitest";
import { csvHref, knownHint, listQuery, sessionLabel } from "./review";

describe("review list query", () => {
  it("sends only the filters that are set", () => {
    expect(listQuery("d1", { status: "", department: "", interest: "", organisingHelp: false })).toEqual({ drive: "d1" });
    expect(listQuery("d1", { status: "pending", department: "CSE", interest: "research", organisingHelp: true })).toEqual({
      drive: "d1",
      status: "pending",
      department: "CSE",
      interest: "research",
      organisingHelp: true,
    });
  });

  it("exports the same filtered list as CSV", () => {
    expect(csvHref("d1", { status: "rejected", department: "", interest: "web_development", organisingHelp: true })).toBe(
      "/api/v1/membership/applications.csv?drive=d1&status=rejected&interest=web_development&organisingHelp=true",
    );
  });
});

describe("known-email hint", () => {
  it("says nothing when the email belongs to nobody", () => {
    expect(knownHint(null)).toBeNull();
  });

  it("names a guest", () => {
    expect(knownHint({ id: "p", handle: "rafi", name: "Rafi", status: "guest", memberSince: null })).toBe("Guest");
  });

  it("gives a Member's membership start year", () => {
    expect(knownHint({ id: "p", handle: "mitu", name: "Mitu", status: "member", memberSince: "2025-03-01" })).toBe("Member since 2025");
  });

  it("keeps the start year next to other statuses", () => {
    expect(knownHint({ id: "p", handle: "x", name: "X", status: "alumni", memberSince: "2019-01-10" })).toBe("Alumni, member since 2019");
    expect(knownHint({ id: "p", handle: "x", name: "X", status: "committee", memberSince: null })).toBe("Committee");
  });
});

describe("sessionLabel", () => {
  it("writes a start year as a session", () => {
    expect(sessionLabel(2025)).toBe("2025-26");
    expect(sessionLabel(2099)).toBe("2099-00");
  });
});
