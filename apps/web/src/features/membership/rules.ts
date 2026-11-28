// The /join form's client-side checks. They mirror apps/api/internal/membership/applications.go (normalise); the
// server is authoritative and answers 422 with the same field names, so its messages land on the same inputs.
import type { ApplicationIn, MembershipStatus } from "./status";

type Options = MembershipStatus["options"];

/** What the form holds while the Applicant types: plain strings, normalised on submit. */
export type Draft = {
  fullName: string;
  email: string;
  phone: string;
  whatsapp: string;
  registrationNo: string;
  department: string;
  session: string;
  bloodGroup: string;
  interests: string[];
  otherInterest: string;
  skills: string[];
  comments: string;
  organisingHelp: boolean;
};

export const blankDraft = (): Draft => ({
  fullName: "",
  email: "",
  phone: "",
  whatsapp: "",
  registrationNo: "",
  department: "",
  session: "",
  bloodGroup: "",
  interests: [],
  otherInterest: "",
  skills: [],
  comments: "",
  organisingHelp: false,
});

export const LIMITS = { name: 120, email: 254, otherInterest: 200, skills: 30, skill: 40, comments: 2000 } as const;

const REG_NO = /^(\d{10}|\d{12})$/;

const squash = (s: string) => s.trim().split(/\s+/).filter(Boolean).join(" ");
const EMAIL = /^[^\s@<>()",;:]+@[^\s@<>()",;:]+\.[^\s@<>()",;:]+$/;

/** Drops spaces, dashes, dots and parentheses; valid is an optional + and 7 to 15 digits. */
export function normalisePhone(s: string): { value: string; ok: boolean } {
  const value = s.trim().replace(/[\s\-.()]/g, "");
  return { value, ok: /^\+?\d{7,15}$/.test(value) };
}

/** "2025-331 042" and "2025331042" are the same student. */
export const normaliseRegistrationNo = (s: string) => s.trim().replace(/[\s-]/g, "").toUpperCase();

export function validateApplication(d: Draft, options: Options): { body?: ApplicationIn; errors: Record<string, string> } {
  const errors: Record<string, string> = {};
  const fail = (field: string, msg: string) => {
    errors[field] ??= msg;
  };
  const required = "is required";

  const fullName = squash(d.fullName);
  if (!fullName) fail("fullName", required);
  else if (fullName.length > LIMITS.name) fail("fullName", `must be at most ${LIMITS.name} characters`);

  const email = d.email.trim().toLowerCase();
  if (!email) fail("email", required);
  else if (email.length > LIMITS.email || !EMAIL.test(email)) fail("email", "must be a valid email address");

  const phone = normalisePhone(d.phone);
  if (!phone.value) fail("phone", required);
  else if (!phone.ok) fail("phone", "enter a phone number with 7 to 15 digits");

  const whatsapp = normalisePhone(d.whatsapp);
  if (whatsapp.value && !whatsapp.ok) fail("whatsapp", "enter a phone number with 7 to 15 digits");

  const session = Number(d.session);
  const sessionOK = options.sessions.some((s) => s.year === session);

  // A SUST registration number is the session's start year, a 3-digit department code and a serial, 10 or 12
  // digits in all. The department code is not checked.
  const registrationNo = normaliseRegistrationNo(d.registrationNo);
  if (!registrationNo) fail("registrationNo", required);
  else if (!REG_NO.test(registrationNo)) fail("registrationNo", "use the 10 or 12 digits of your SUST registration number");
  else if (sessionOK && !registrationNo.startsWith(String(session)))
    fail("registrationNo", `should start with your session year, ${session}`);

  if (!d.department) fail("department", required);
  else if (!options.departments.some((o) => o.value === d.department)) fail("department", "pick a department from the list");

  if (!d.session) fail("session", required);
  else if (!sessionOK) fail("session", "pick a session from the list");

  if (!d.bloodGroup) fail("bloodGroup", required);
  else if (!(options.bloodGroups as string[]).includes(d.bloodGroup)) fail("bloodGroup", "pick a blood group from the list");

  const otherInterest = d.otherInterest.trim();
  if (otherInterest.length > LIMITS.otherInterest) fail("otherInterest", `must be at most ${LIMITS.otherInterest} characters`);
  if (d.interests.some((i) => !options.interests.some((o) => o.value === i))) fail("interests", "pick interests from the list");
  if (new Set(d.interests).size !== d.interests.length) fail("interests", "each interest only once");
  if (d.interests.length === 0 && !otherInterest) fail("interests", "pick at least one interest, or describe one under Other");

  const skills: string[] = [];
  for (const raw of d.skills) {
    const s = squash(raw);
    if (s && !skills.some((x) => x.toLowerCase() === s.toLowerCase())) skills.push(s);
  }
  if (skills.length > LIMITS.skills) fail("skills", `at most ${LIMITS.skills} skills`);
  if (skills.some((s) => s.length > LIMITS.skill)) fail("skills", `each skill at most ${LIMITS.skill} characters`);

  const comments = d.comments.trim();
  if (comments.length > LIMITS.comments) fail("comments", `must be at most ${LIMITS.comments} characters`);

  if (Object.keys(errors).length > 0) return { errors };
  return {
    errors,
    body: {
      fullName,
      email,
      phone: phone.value,
      whatsapp: whatsapp.value || null,
      registrationNo,
      department: d.department as ApplicationIn["department"],
      session,
      bloodGroup: d.bloodGroup as ApplicationIn["bloodGroup"],
      interests: d.interests as ApplicationIn["interests"],
      otherInterest,
      skills,
      comments,
      organisingHelp: d.organisingHelp,
    },
  };
}
