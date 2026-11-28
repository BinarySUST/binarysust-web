// Status responses for tests: what GET /membership/status returns with and without an open drive.
import type { MembershipStatus } from "./status";

const options: MembershipStatus["options"] = {
  departments: [
    { value: "CSE", label: "Computer Science and Engineering", school: "Applied Sciences and Technology" },
    { value: "EEE", label: "Electrical and Electronic Engineering", school: "Applied Sciences and Technology" },
    { value: "PHY", label: "Physics", school: "Physical Sciences" },
  ],
  sessions: [
    { year: 2026, label: "2026-27" },
    { year: 2025, label: "2025-26" },
    { year: 2020, label: "2020-21" },
  ],
  interests: [
    { value: "competitive_programming", label: "Competitive programming" },
    { value: "web_development", label: "Web development" },
  ],
  bloodGroups: ["A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"],
};

export const status = {
  open: { open: true, label: "2026-27 intake", options },
  closed: { open: false, label: null, options },
} satisfies Record<string, MembershipStatus>;
