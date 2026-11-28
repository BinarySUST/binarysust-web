// Reviewing a drive's Membership Applications: pick a drive, filter, export to CSV, open one in the detail panel
// and reject it with an optional reason. Approval (#13) adds its buttons through ApplicationsTable's `select` and
// ApplicationDetails' `actions`.
import { type FormEvent, useState } from "react";
import { Icon } from "~/components/Icon";
import { ConfirmDialog, Empty, ErrorBox, Field, Loading } from "~/dashboard/ui";
import { Button, buttonVariants } from "@binarysust/ui/components/button";
import { NativeSelect } from "@binarysust/ui/components/native-select";
import { Textarea } from "@binarysust/ui/components/textarea";
import { type Drive, useApplication, useApplications, useRejectApplication } from "../queries";
import { APPLICATION_STATUSES, type Filters, csvHref, listQuery, noFilters } from "../review";
import { useMembershipStatus } from "../status";
import { ApplicationDetails, ApplicationsTable, type Options } from "./ApplicationViews";

const statusLabel = { pending: "Pending", approved: "Approved", rejected: "Rejected" } as const;

export function ApplicationsReview({ drives }: { drives: Drive[] }) {
  // The open drive, else the newest one.
  const [driveId, setDriveId] = useState<string | null>(null);
  const drive = drives.find((d) => d.id === driveId) ?? drives.find((d) => d.closedAt === null) ?? drives[0];
  const [filters, setFilters] = useState<Filters>({ ...noFilters, status: "pending" });
  const [openId, setOpenId] = useState<string | null>(null);
  const options = useMembershipStatus().status?.options;
  const list = useApplications(drive ? listQuery(drive.id, filters) : null);

  if (!drive) return null;
  const set = (patch: Partial<Filters>) => setFilters((f) => ({ ...f, ...patch }));

  return (
    <section aria-labelledby="applications" className="space-y-4">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <h2 id="applications" className="text-lg font-semibold">
          Membership Applications
        </h2>
        <a href={csvHref(drive.id, filters)} download className={buttonVariants({ variant: "outline", size: "sm" })}>
          <Icon name="file" size={16} /> Export CSV
        </a>
      </div>

      <div className="flex flex-wrap items-end gap-3">
        <Field label="Drive">
          <NativeSelect value={drive.id} onChange={(e) => (setDriveId(e.target.value), setOpenId(null))}>
            {drives.map((d) => (
              <option key={d.id} value={d.id}>
                {d.label}
                {d.closedAt === null ? " (open)" : ""}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <Field label="Status">
          <NativeSelect value={filters.status} onChange={(e) => set({ status: e.target.value as Filters["status"] })}>
            <option value="">Any status</option>
            {APPLICATION_STATUSES.map((s) => (
              <option key={s} value={s}>
                {statusLabel[s]}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <Field label="Department">
          <NativeSelect value={filters.department} onChange={(e) => set({ department: e.target.value })}>
            <option value="">Any department</option>
            {options?.departments.map((d) => (
              <option key={d.value} value={d.value}>
                {d.label}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <Field label="Interest">
          <NativeSelect value={filters.interest} onChange={(e) => set({ interest: e.target.value })}>
            <option value="">Any interest</option>
            {options?.interests.map((i) => (
              <option key={i.value} value={i.value}>
                {i.label}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <label className="flex items-center gap-2 pb-2 text-sm font-semibold">
          <input type="checkbox" checked={filters.organisingHelp} onChange={(e) => set({ organisingHelp: e.target.checked })} />
          Wants to help organise
        </label>
      </div>

      {openId ? <DetailPanel id={openId} options={options} onClose={() => setOpenId(null)} /> : null}

      {list.error ? (
        <ErrorBox error={list.error} retry={() => void list.refetch()} />
      ) : !list.data ? (
        <Loading what="Loading applications" />
      ) : list.data.length === 0 ? (
        <Empty>No application matches these filters.</Empty>
      ) : (
        <>
          <p className="text-sm text-ink-2 tabular">
            {list.data.length} application{list.data.length === 1 ? "" : "s"}
          </p>
          <ApplicationsTable applications={list.data} options={options} onOpen={setOpenId} />
        </>
      )}
    </section>
  );
}

function DetailPanel({ id, options, onClose }: { id: string; options: Options | undefined; onClose: () => void }) {
  const q = useApplication(id);
  if (q.error) return <ErrorBox error={q.error} retry={() => void q.refetch()} />;
  if (!q.data) return <Loading what="Loading the application" />;
  return <ApplicationDetails application={q.data} options={options} onClose={onClose} actions={<RejectForm id={id} />} />;
}

function RejectForm({ id }: { id: string }) {
  const reject = useRejectApplication();
  const [reason, setReason] = useState("");
  const [confirm, setConfirm] = useState(false);
  function submit(e: FormEvent) {
    e.preventDefault();
    setConfirm(true);
  }
  return (
    <form onSubmit={submit} className="max-w-xl space-y-3" aria-label="Reject this application">
      <Field label="Reason (optional)" hint='Sent to the Applicant, e.g. "Not a SUST student". Leave blank for a generic email.'>
        <Textarea value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} rows={2} />
      </Field>
      <Button type="submit" variant="outline">
        Reject application
      </Button>
      <p className="text-sm text-ink-3">Decisions are final. The Applicant can apply again in this drive.</p>
      <ConfirmDialog
        open={confirm}
        title="Reject this application?"
        confirmLabel="Reject and email"
        pending={reject.isPending}
        error={reject.error}
        onClose={() => setConfirm(false)}
        onConfirm={() => reject.mutate({ id, reason }, { onSuccess: () => (setReason(""), setConfirm(false)) })}
      >
        <p>
          The Applicant gets an email{reason.trim() ? ` with the reason: "${reason.trim()}"` : " without a reason"}. This cannot be undone.
        </p>
      </ConfirmDialog>
    </form>
  );
}
