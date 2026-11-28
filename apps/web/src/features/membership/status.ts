// The live Membership Drive status for public pages. /join, the header and the home page ask it in the browser
// (no-store), so opening or closing a drive needs no republish. Dashboard queries live in ./queries.
import { type Schemas, api, unwrap } from "@binarysust/api-client";
import { useEffect, useState } from "react";

export type MembershipStatus = Schemas["membership.Status"];
export type ApplicationIn = Schemas["membership.ApplicationIn"];

// One request per page load, shared by every island that asks.
let pending: Promise<MembershipStatus> | null = null;

export function fetchStatus(fresh = false): Promise<MembershipStatus> {
  if (!pending || fresh) {
    pending = api
      .GET("/api/v1/membership/status", { cache: "no-store" })
      .then(unwrap)
      .catch((e: unknown) => {
        pending = null; // let the next caller retry
        throw e;
      });
  }
  return pending;
}

/** undefined while loading (and during pre-render), null when the API could not be reached. */
export type StatusState = MembershipStatus | null | undefined;

export function useMembershipStatus(): { status: StatusState; retry: () => void } {
  const [status, setStatus] = useState<StatusState>(undefined);
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    let live = true;
    fetchStatus(attempt > 0)
      .then((s) => live && setStatus(s))
      .catch(() => live && setStatus(null));
    return () => {
      live = false;
    };
  }, [attempt]);
  return {
    status,
    retry: () => {
      setStatus(undefined);
      setAttempt((n) => n + 1);
    },
  };
}

/** True only once the live status says a drive is open. For the header and home links to /join. */
export function useDriveOpen(): boolean {
  return useMembershipStatus().status?.open === true;
}

export async function submitApplication(body: ApplicationIn) {
  return unwrap(await api.POST("/api/v1/membership/applications", { body }));
}
