import { useEffect, useState } from "react";
import { warmApi } from "@binarysust/api-client";
import { PageHead } from "~/components/Page";
import { useMembershipStatus } from "../status";
import { JoinView, type Outcome } from "./JoinView";

export function JoinPage() {
  const { status, retry } = useMembershipStatus();
  const [outcome, setOutcome] = useState<Outcome>(null);
  useEffect(() => warmApi(), []);
  return (
    <>
      <PageHead
        title="Join Binary SUST"
        lede="Any SUST student can apply to become a member while a Membership Drive is open. It takes about two minutes."
      />
      <div className="mx-auto max-w-7xl px-4 pb-8 sm:px-6">
        <JoinView status={status} outcome={outcome} onOutcome={setOutcome} retry={retry} />
      </div>
    </>
  );
}
