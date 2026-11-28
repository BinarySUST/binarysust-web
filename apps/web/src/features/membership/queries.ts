// Membership's dashboard queries: one query key per resource, one hook per call. Public pages use ./status instead.
import { type Schemas, api, unwrap } from "@binarysust/api-client";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { invalidate } from "~/dashboard/ui";
import type { ListQuery } from "./review";

export type Drive = Schemas["membership.Drive"];

export const membershipKeys = {
  drives: ["membership", "drives"] as const,
  applications: ["membership", "applications"] as const, // prefix of every list and detail
  list: (q: ListQuery) => ["membership", "applications", "list", q] as const,
  application: (id: string) => ["membership", "applications", id] as const,
};

/** A drive's applications with the review filters (see ../review listQuery). */
export function useApplications(q: ListQuery | null) {
  return useQuery({
    queryKey: membershipKeys.list(q ?? { drive: "" }),
    enabled: q !== null,
    queryFn: async () => unwrap(await api.GET("/api/v1/membership/applications", { params: { query: q! } })),
  });
}

export function useApplication(id: string | null) {
  return useQuery({
    queryKey: membershipKeys.application(id ?? ""),
    enabled: id !== null,
    queryFn: async () => unwrap(await api.GET("/api/v1/membership/applications/{id}", { params: { path: { id: id! } } })),
  });
}

/** Reject one pending application; a blank reason sends the generic email. 409 once decided. */
export function useRejectApplication() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, reason }: { id: string; reason: string }) =>
      unwrap(
        await api.POST("/api/v1/membership/applications/{id}/reject", {
          params: { path: { id } },
          body: reason.trim() ? { reason: reason.trim() } : {},
        }),
      ),
    onSettled: () => invalidate(qc, membershipKeys.applications),
  });
}

/** Approve one pending application: the Applicant becomes a Member and gets an email. 409 once decided. */
export function useApproveApplication() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => unwrap(await api.POST("/api/v1/membership/applications/{id}/approve", { params: { path: { id } } })),
    onSettled: () => invalidate(qc, membershipKeys.applications, ["people"]),
  });
}

/** Approve many applications, each on its own; the result per id says approved, already decided, not found or failed. */
export function useApproveApplications() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (ids: string[]) => unwrap(await api.POST("/api/v1/membership/applications/approve", { body: { ids } })),
    onSettled: () => invalidate(qc, membershipKeys.applications, ["people"]),
  });
}

export function useDrives() {
  return useQuery({ queryKey: membershipKeys.drives, queryFn: async () => unwrap(await api.GET("/api/v1/membership/drives")) });
}

export function useOpenDrive() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (label: string) => unwrap(await api.POST("/api/v1/membership/drives", { body: { label } })),
    onSettled: () => invalidate(qc, membershipKeys.drives),
  });
}

export function useCloseDrive() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => unwrap(await api.POST("/api/v1/membership/drives/{id}/close", { params: { path: { id } } })),
    onSettled: () => invalidate(qc, membershipKeys.drives),
  });
}
