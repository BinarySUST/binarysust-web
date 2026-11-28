// Reviewing Membership Applications: the list's filters, the CSV link and the known-email hint. Pure, so the
// dashboard views and their tests share them.
import { API_BASE, type Schemas } from "@binarysust/api-client";

export type Application = Schemas["membership.Application"];
export type ApplicationStatus = Schemas["membership.ApplicationStatus"];
export type KnownPerson = Schemas["membership.KnownPerson"];
export type ApprovalResult = Schemas["membership.ApprovalResult"];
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

/** The ids a bulk approval can take: decisions are final, so only pending applications. */
export const pendingIds = (apps: Application[]) => apps.filter((a) => a.status === "pending").map((a) => a.id);

/** A new selection with id added, or removed if it was there. */
export function toggled(selected: ReadonlySet<string>, id: string): Set<string> {
  const next = new Set(selected);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  return next;
}

const were = (n: number) => (n === 1 ? "was" : "were");

/**
 * "Approved 2 applications. 1 was already decided. 1 was not found. 1 failed: try it again." for a bulk approval's
 * results. A failed one is still pending, so approving it again may work.
 */
export function approvalSummary(results: ApprovalResult[]): string {
  const n = (o: ApprovalResult["outcome"]) => results.filter((r) => r.outcome === o).length;
  const approved = n("approved");
  const decided = n("already_decided");
  const missing = n("not_found");
  const failed = n("failed");
  return [
    `Approved ${approved} ${approved === 1 ? "application" : "applications"}.`,
    decided ? `${decided} ${were(decided)} already decided.` : "",
    missing ? `${missing} ${were(missing)} not found.` : "",
    failed ? `${failed} failed: try ${failed === 1 ? "it" : "them"} again.` : "",
  ]
    .filter(Boolean)
    .join(" ");
}
