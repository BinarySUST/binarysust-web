// Dashboard "Applications" (membership.review): open and close Membership Drives, then review a drive's applications
// (ApplicationsReview). Opening or closing takes effect on /join right away; nothing is republished.
import { Link } from "@tanstack/react-router";
import { type FormEvent, useState } from "react";
import type { SectionProps } from "~/dashboard/sections";
import { ConfirmDialog, Empty, ErrorBox, Field, Loading, SectionHead, Table, fieldErrors, td } from "~/dashboard/ui";
import { formatFull, formatTime } from "~/lib/format";
import { Button, buttonVariants } from "@binarysust/ui/components/button";
import { Input } from "@binarysust/ui/components/input";
import { type Drive, useCloseDrive, useDrives, useOpenDrive } from "../queries";
import { ApplicationsReview } from "./ApplicationsReview";

export function ApplicationsSection(_: SectionProps) {
  const q = useDrives();
  const open = q.data?.find((d) => d.closedAt === null);
  return (
    <>
      <SectionHead title="Applications">
        <Link to="/dashboard/applications/poster" className={buttonVariants({ variant: "outline" })}>
          Print poster
        </Link>
      </SectionHead>
      {q.error ? (
        <ErrorBox error={q.error} retry={() => void q.refetch()} />
      ) : !q.data ? (
        <Loading what="Loading Membership Drives" />
      ) : (
        <div className="space-y-10">
          {open ? <OpenDrive drive={open} /> : <StartDrive />}
          <ApplicationsReview drives={q.data} />
          <DriveHistory drives={q.data} />
        </div>
      )}
    </>
  );
}

const when = (iso: string) => `${formatFull(iso)}, ${formatTime(iso)}`;

function OpenDrive({ drive }: { drive: Drive }) {
  const close = useCloseDrive();
  const [confirm, setConfirm] = useState(false);
  return (
    <section aria-labelledby="open-drive" className="sheet space-y-3 px-5 py-5">
      <h2 id="open-drive" className="text-lg font-semibold">
        Open: {drive.label}
      </h2>
      <p className="text-ink-2">
        Since {when(drive.openedAt)}. Students can apply at{" "}
        <a href="/join" className="link">
          /join
        </a>
        .
      </p>
      <Button variant="outline" onClick={() => setConfirm(true)}>
        Close this drive
      </Button>
      <ConfirmDialog
        open={confirm}
        title={`Close ${drive.label}?`}
        confirmLabel="Close drive"
        pending={close.isPending}
        error={close.error}
        onClose={() => setConfirm(false)}
        onConfirm={() => close.mutate(drive.id, { onSuccess: () => setConfirm(false) })}
      >
        <p>/join stops taking applications right away. Applications already sent are kept.</p>
      </ConfirmDialog>
    </section>
  );
}

function StartDrive() {
  const openDrive = useOpenDrive();
  const [label, setLabel] = useState("");
  function submit(e: FormEvent) {
    e.preventDefault();
    openDrive.mutate(label, { onSuccess: () => setLabel("") });
  }
  const errors = fieldErrors(openDrive.error);
  return (
    <form onSubmit={submit} aria-labelledby="start-drive" className="sheet max-w-xl space-y-4 px-5 py-5">
      <h2 id="start-drive" className="text-lg font-semibold">
        No drive is open
      </h2>
      <p className="text-ink-2">Open a Membership Drive for an intake, and /join starts taking applications right away.</p>
      <Field label="Intake" hint='For example "2026-27 intake".' error={errors.label}>
        <Input value={label} onChange={(e) => setLabel(e.target.value)} maxLength={80} required />
      </Field>
      {openDrive.error && !errors.label ? <ErrorBox error={openDrive.error} /> : null}
      <Button type="submit" disabled={openDrive.isPending}>
        {openDrive.isPending ? "Opening…" : "Open drive"}
      </Button>
    </form>
  );
}

function DriveHistory({ drives }: { drives: Drive[] }) {
  return (
    <section aria-labelledby="drives" className="space-y-4">
      <h2 id="drives" className="text-lg font-semibold">
        Membership Drives
      </h2>
      {drives.length === 0 ? (
        <Empty>No drive has been opened yet.</Empty>
      ) : (
        <Table head={["Intake", "Opened", "Closed"]}>
          {drives.map((d) => (
            <tr key={d.id}>
              <td className={`${td} font-semibold`}>{d.label}</td>
              <td className={`${td} tabular`}>{when(d.openedAt)}</td>
              <td className={`${td} tabular`}>{d.closedAt ? when(d.closedAt) : "Open"}</td>
            </tr>
          ))}
        </Table>
      )}
    </section>
  );
}
