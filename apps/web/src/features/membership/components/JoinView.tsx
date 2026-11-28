// /join: a pre-rendered shell whose content depends on the live Membership Drive status. The page around it is
// static; whether the form shows, and its option lists, come from GET /membership/status on load.
import type { ReactNode } from "react";
import { buttonVariants } from "@binarysust/ui/components/button";
import { BRAND } from "@binarysust/ui/lib/brand";
import { Icon } from "~/components/Icon";
import type { StatusState } from "../status";
import { JoinForm } from "./JoinForm";

/** What happened to a submission: accepted, refused as a duplicate, or refused because the drive closed. */
export type Outcome = "submitted" | "already_applied" | "closed" | null;

type Props = { status: StatusState; outcome: Outcome; onOutcome: (o: Outcome) => void; retry: () => void };

export function JoinView({ status, outcome, onOutcome, retry }: Props) {
  if (status === undefined) {
    return (
      <Notice>
        <p className="text-ink-2" role="status">
          Checking whether applications are open…
        </p>
      </Notice>
    );
  }
  if (status === null) {
    return (
      <Notice title="Could not reach the server">
        <p className="text-ink-2">The server may be waking up after a quiet spell. It can take up to a minute.</p>
        <button type="button" onClick={retry} className={buttonVariants({ className: "mt-5" })}>
          Try again
        </button>
      </Notice>
    );
  }
  if (outcome === "submitted") {
    return (
      <Notice title="Application received" icon="check">
        <p className="text-ink-2">
          Thank you. The committee reviews applications after the drive{status.label ? ` (${status.label})` : ""}, and you will get an email
          when yours is decided.
        </p>
        <HomeLink />
      </Notice>
    );
  }
  if (outcome === "already_applied") {
    return (
      <Notice title="You have already applied" icon="check">
        <p className="text-ink-2">
          An application with this email or registration number is already in for this drive, and your first one counts. You will get an
          email when it is decided.
        </p>
        <HomeLink />
      </Notice>
    );
  }
  if (outcome === "closed" || !status.open) {
    return (
      <Notice title="Registration is closed">
        <p className="text-ink-2">
          The club takes new members during a Membership Drive, usually at the start of a session. Until the next one opens, come to an
          event or write to{" "}
          <a href={`mailto:${BRAND.email}`} className="link">
            {BRAND.email}
          </a>
          .
        </p>
        <a href="/events" className={buttonVariants({ variant: "outline", className: "mt-5" })}>
          See upcoming events <Icon name="arrow" size={18} />
        </a>
      </Notice>
    );
  }
  return <JoinForm status={status} onOutcome={onOutcome} />;
}

function Notice({ title, icon, children }: { title?: string; icon?: "check"; children: ReactNode }) {
  return (
    <div className="sheet max-w-2xl px-5 py-6 sm:px-8" aria-live="polite">
      {title && (
        <h2 className="display flex items-center gap-2 text-[1.5rem]">
          {icon && <Icon name={icon} size={22} className="text-primary-ink" />}
          {title}
        </h2>
      )}
      <div className={title ? "mt-3" : ""}>{children}</div>
    </div>
  );
}

function HomeLink() {
  return (
    <a href="/" className="more mt-5 text-sm">
      Back to the home page <Icon name="arrow" size={16} />
    </a>
  );
}
