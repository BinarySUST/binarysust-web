// A link to /join that appears only while the live status says a Membership Drive is open, so the header and home
// page need no republish when a drive opens or closes. Renders nothing during pre-render and while loading.
import type { ReactNode } from "react";
import { useDriveOpen } from "../status";

export function JoinLink({ className, children, onClick }: { className?: string; children: ReactNode; onClick?: () => void }) {
  const open = useDriveOpen();
  if (!open) return null;
  return (
    <a href="/join" className={className} onClick={onClick}>
      {children}
    </a>
  );
}
