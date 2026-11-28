import { describe, expect, it } from "vitest";
import { applications } from "./fixtures";
import { approvalSummary, csvHref, knownHint, listQuery, pendingIds, sessionLabel, toggled } from "./review";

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

describe("bulk approval", () => {
  it("selects only pending applications", () => {
    expect(pendingIds([applications.pending, applications.rejected, applications.member, applications.approved])).toEqual(["a1", "a2"]);
  });

  it("toggles one id in the selection without changing the old set", () => {
    const before = new Set(["a1"]);
    expect([...toggled(before, "a2")]).toEqual(["a1", "a2"]);
    expect([...toggled(before, "a1")]).toEqual([]);
    expect([...before]).toEqual(["a1"]);
  });

  it("summarises the result for each id", () => {
    expect(
      approvalSummary([
        { id: "a1", outcome: "approved", application: applications.approved },
        { id: "a2", outcome: "approved", application: applications.approved },
        { id: "a3", outcome: "already_decided", application: null },
        { id: "a5", outcome: "not_found", application: null },
      ]),
    ).toBe("Approved 2 applications. 1 was already decided. 1 was not found.");
    expect(approvalSummary([{ id: "a1", outcome: "approved", application: applications.approved }])).toBe("Approved 1 application.");
    expect(
      approvalSummary([
        { id: "a3", outcome: "already_decided", application: null },
        { id: "a4", outcome: "already_decided", application: null },
      ]),
    ).toBe("Approved 0 applications. 2 were already decided.");
    expect(
      approvalSummary([
        { id: "a1", outcome: "approved", application: applications.approved },
        { id: "a6", outcome: "failed", application: null },
      ]),
    ).toBe("Approved 1 application. 1 failed: try it again.");
  });
});
