// Reviewing Membership Applications: the list's filters, the CSV link and the known-email hint. Pure, so the
// dashboard views and their tests share them.
import { API_BASE, type Schemas } from "@binarysust/api-client";

export type Application = Schemas["membership.Application"];
export type ApplicationStatus = Schemas["membership.ApplicationStatus"];
export type KnownPerson = Schemas["membership.KnownPerson"];
export type ListQuery = {
  drive: string;
  status?: ApplicationStatus;
  department?: Schemas["membership.Department"];
  interest?: Schemas["membership.Interest"];
  organisingHelp?: boolean;
};

export const APPLICATION_STATUSES: ApplicationStatus[] = ["pending", "approved", "rejected"];

/** The review table's filters. Empty strings and false mean "any". */
export type Filters = { status: ApplicationStatus | ""; department: string; interest: string; organisingHelp: boolean };

export const noFilters: Filters = { status: "", department: "", interest: "", organisingHelp: false };

/** The query for GET /membership/applications (and its CSV): only the filters that are set. */
export function listQuery(drive: string, f: Filters): ListQuery {
  const q: ListQuery = { drive };
  if (f.status) q.status = f.status;
  if (f.department) q.department = f.department as ListQuery["department"];
  if (f.interest) q.interest = f.interest as ListQuery["interest"];
  if (f.organisingHelp) q.organisingHelp = true;
  return q;
}

/** The CSV export of the same filtered list. A plain link: the browser sends the session cookie. */
export function csvHref(drive: string, f: Filters): string {
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(listQuery(drive, f))) params.set(k, String(v));
  return `${API_BASE}/membership/applications.csv?${params.toString()}`;
}

const statusLabel: Record<KnownPerson["status"], string> = {
  committee: "Committee",
  advisor: "Advisor",
  member: "Member",
  alumni: "Alumni",
  guest: "Guest",
};

/** "Member since 2025", "Guest", ...: who the application's email already belongs to, or null for nobody. */
export function knownHint(k: KnownPerson | null): string | null {
  if (!k) return null;
  const since = k.memberSince?.slice(0, 4);
  if (k.status === "member" && since) return `Member since ${since}`;
  return since ? `${statusLabel[k.status]}, member since ${since}` : statusLabel[k.status];
}

/** 2025 is the "2025-26" session. */
export const sessionLabel = (year: number) => `${year}-${String((year + 1) % 100).padStart(2, "0")}`;
