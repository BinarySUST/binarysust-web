// Presentational views for reviewing Membership Applications: the table and the detail panel. No queries or router
// links here, so they render in tests; ApplicationsReview wires them up.
import type { ComponentProps, ReactNode } from "react";
import { Table, td } from "~/dashboard/ui";
import { formatFull, formatShort, formatTime } from "~/lib/format";
import { APPLICATION_STATUS_LABEL } from "@binarysust/api-client";
import { Badge } from "@binarysust/ui/components/badge";
import { Button } from "@binarysust/ui/components/button";
import { type Application, type ApplicationStatus, knownHint, MAX_BULK_APPROVAL } from "../review";
import type { MembershipStatus } from "../status";

export type Options = MembershipStatus["options"];
type BadgeProps = ComponentProps<typeof Badge>;

const label = (list: { value: string; label: string }[] | undefined, v: string) => list?.find((o) => o.value === v)?.label ?? v;

const statusVariant = { pending: "outline", approved: "default", rejected: "destructive" } as const satisfies Record<
  ApplicationStatus,
  BadgeProps["variant"]
>;

/** An application's status as a design-system tag (apps/web/DESIGN.md "Components"). */
export function StatusBadge({ status }: { status: ApplicationStatus }) {
  return <Badge variant={statusVariant[status]}>{APPLICATION_STATUS_LABEL[status]}</Badge>;
}

/**
 * The review table. `select` (optional) renders a leading cell per row, e.g. a checkbox for bulk decisions; pass
 * `selectHead` for its header.
 */
export function ApplicationsTable({
  applications,
  options,
  onOpen,
  select,
  selectHead = "",
}: {
  applications: Application[];
  options: Options | undefined;
  onOpen: (id: string) => void;
  select?: (a: Application) => ReactNode;
  selectHead?: string;
}) {
  const head = ["Applicant", "Department", "Session", "Organising", "Status", "Applied"];
  return (
    <Table head={select ? [selectHead, ...head] : head}>
      {applications.map((a) => {
        const hint = knownHint(a.knownPerson);
        return (
          <tr key={a.id}>
            {select ? <td className={td}>{select(a)}</td> : null}
            <td className={td}>
              <button type="button" className="link text-left font-semibold text-ink" onClick={() => onOpen(a.id)}>
                {a.fullName}
              </button>
              <span className="block text-sm text-ink-3">
                {a.email}
                {hint ? ` · ${hint}` : ""}
              </span>
            </td>
            <td className={`${td} text-sm`}>{label(options?.departments, a.department)}</td>
            <td className={`${td} tabular`}>{a.sessionLabel}</td>
            <td className={td}>{a.organisingHelp ? "Yes" : "No"}</td>
            <td className={td}>
              <StatusBadge status={a.status} />
            </td>
            <td className={`${td} tabular text-sm`}>{formatShort(a.createdAt)}</td>
          </tr>
        );
      })}
    </Table>
  );
}

function Row({ term, children }: { term: string; children: ReactNode }) {
  return (
    <div className="grid gap-1 py-2 sm:grid-cols-[11rem_1fr]">
      <dt className="text-sm font-semibold text-ink-2">{term}</dt>
      <dd>{children}</dd>
    </div>
  );
}

const when = (iso: string) => `${formatFull(iso)}, ${formatTime(iso)}`;

/**
 * Every detail of one application, with the known-email hint. `actions` (reject, approve) show only while the
 * application is pending: decisions are final.
 */
export function ApplicationDetails({
  application: a,
  options,
  actions,
  onClose,
}: {
  application: Application;
  options: Options | undefined;
  actions?: ReactNode;
  onClose?: () => void;
}) {
  const hint = knownHint(a.knownPerson);
  const interests = [...a.interests.map((i) => label(options?.interests, i)), ...(a.otherInterest ? [a.otherInterest] : [])];
  return (
    <section aria-labelledby={`application-${a.id}`} className="sheet space-y-4 px-5 py-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 id={`application-${a.id}`} className="text-xl font-semibold">
            {a.fullName}
          </h2>
          <p className="text-ink-2">
            <StatusBadge status={a.status} /> Applied {when(a.createdAt)}
          </p>
        </div>
        {onClose ? (
          <Button type="button" variant="outline" size="sm" onClick={onClose}>
            Close
          </Button>
        ) : null}
      </div>

      <p role="note" className="rounded-lg border border-line bg-ground-2 px-4 py-3 text-sm">
        {a.knownPerson && hint ? (
          <>
            This email belongs to {a.knownPerson.name} (@{a.knownPerson.handle}): <strong>{hint}</strong>. Approval updates that Person
            instead of creating a new one.
          </>
        ) : (
          "No Person has this email yet. Approval creates one."
        )}
      </p>

      <dl className="divide-y divide-line">
        <Row term="Email">{a.email}</Row>
        <Row term="Phone">{a.phone}</Row>
        <Row term="WhatsApp">{a.whatsapp ?? "Same as phone / not given"}</Row>
        <Row term="Registration no.">
          <span className="tabular">{a.registrationNo}</span>
        </Row>
        <Row term="Department">{label(options?.departments, a.department)}</Row>
        <Row term="Session">{a.sessionLabel}</Row>
        <Row term="Blood group">{a.bloodGroup}</Row>
        <Row term="Interests">{interests.join(", ") || "None"}</Row>
        <Row term="Skills">{a.skills.length ? a.skills.join(", ") : "None"}</Row>
        <Row term="Organising">
          {a.organisingHelp ? "Wants to help organise on-site programs" : "Does not want to help organise on-site programs"}
        </Row>
        <Row term="Comments">{a.comments ? <span className="whitespace-pre-line">{a.comments}</span> : "None"}</Row>
        {a.status !== "pending" ? (
          <Row term="Decision">
            {APPLICATION_STATUS_LABEL[a.status]}
            {a.decidedAt ? ` on ${when(a.decidedAt)}` : ""}
            {a.decidedBy ? ` by ${a.decidedBy}` : ""}
            {a.rejectionReason ? <span className="block">Reason: {a.rejectionReason}</span> : null}
          </Row>
        ) : null}
      </dl>

      {a.status === "pending" && actions ? <div className="border-t border-line pt-4">{actions}</div> : null}
    </section>
  );
}

/**
 * The action bar for bulk approval. Hidden with nothing selected, except to show the last result (`summary`).
 */
export function BulkApproveBar({
  count,
  onApprove,
  onClear,
  summary,
}: {
  count: number;
  onApprove: () => void;
  onClear: () => void;
  summary?: string | null;
}) {
  if (count === 0 && !summary) return null;
  const tooMany = count > MAX_BULK_APPROVAL;
  return (
    <div
      className="flex flex-wrap items-center gap-3 rounded-lg border border-line bg-ground-2 px-4 py-3"
      role="region"
      aria-label="Bulk approval"
    >
      {count > 0 ? (
        <>
          <span className="font-semibold tabular">{count} selected</span>
          <Button type="button" size="sm" onClick={onApprove} disabled={tooMany}>
            Approve {count}
          </Button>
          <Button type="button" size="sm" variant="outline" onClick={onClear}>
            Clear selection
          </Button>
          {tooMany ? (
            <p role="status" className="text-sm text-ink-2">
              Approve at most {MAX_BULK_APPROVAL} at once, so the welcome emails stay under the daily sending limit.
            </p>
          ) : null}
        </>
      ) : null}
      {summary ? (
        <p role="status" className="text-sm text-ink-2">
          {summary}
        </p>
      ) : null}
    </div>
  );
}
