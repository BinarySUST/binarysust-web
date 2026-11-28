// Membership's dashboard queries: one query key per resource, one hook per call. Public pages use ./status instead.
import { type Schemas, api, unwrap } from "@binarysust/api-client";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { invalidate } from "~/dashboard/ui";

export type Drive = Schemas["membership.Drive"];

export const membershipKeys = {
  drives: ["membership", "drives"] as const,
};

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
