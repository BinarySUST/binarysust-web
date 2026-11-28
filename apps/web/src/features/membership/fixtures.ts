// Status responses for tests: what GET /membership/status returns with and without an open drive.
import type { Application } from "./review";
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

const base: Application = {
  id: "a1",
  driveId: "d1",
  fullName: "Nusrat Jahan",
  email: "nusrat@example.com",
  phone: "+8801712345678",
  whatsapp: "01812345678",
  registrationNo: "2025331042",
  department: "CSE",
  session: 2025,
  sessionLabel: "2025-26",
  bloodGroup: "O+",
  interests: ["competitive_programming"],
  otherInterest: "Robotics",
  skills: ["C++", "Python"],
  comments: "Looking forward to it.",
  organisingHelp: true,
  status: "pending",
  rejectionReason: null,
  decidedAt: null,
  decidedBy: null,
  personId: null,
  createdAt: "2026-11-20T04:30:00Z",
  knownPerson: null,
};

// Review-list rows: GET /membership/applications.
export const applications = {
  pending: base,
  member: {
    ...base,
    id: "a2",
    fullName: "Mitu Rahman",
    email: "mitu@example.com",
    department: "EEE",
    whatsapp: null,
    otherInterest: "",
    organisingHelp: false,
    knownPerson: { id: "p2", handle: "mitu", name: "Mitu Rahman", status: "member", memberSince: "2025-03-01" },
  },
  rejected: {
    ...base,
    id: "a3",
    fullName: "Prank Name",
    status: "rejected",
    rejectionReason: "Not a SUST student",
    decidedAt: "2026-11-21T05:00:00Z",
    decidedBy: "Reviewer",
  },
  approved: {
    ...base,
    id: "a4",
    fullName: "Tanvir Ahmed",
    email: "tanvir@example.com",
    status: "approved",
    decidedAt: "2026-11-22T06:00:00Z",
    decidedBy: "Reviewer",
    personId: "p4",
    knownPerson: { id: "p4", handle: "tanvir-ahmed", name: "Tanvir Ahmed", status: "member", memberSince: "2026-11-22" },
  },
} satisfies Record<string, Application>;
