import { fetchApi } from "./client";
import { useQuery } from "@tanstack/react-query";

export interface Snapshot {
  id: string;
  timestamp: string;
  status: string;
  size_bytes: number;
  metadata: Record<string, string>;
}

export const getSnapshots = () => fetchApi<Snapshot[]>("/snapshots");
export const getSnapshot = (id: string) => fetchApi<Snapshot>(`/snapshots/${id}`);

export const useSnapshots = () => {
  return useQuery({
    queryKey: ["snapshots"],
    queryFn: getSnapshots,
  });
};

export const useSnapshot = (id: string) => {
  return useQuery({
    queryKey: ["snapshots", id],
    queryFn: () => getSnapshot(id),
    enabled: !!id,
  });
};

export const captureSnapshot = (opts?: { tags?: string[], notes?: string, plugins?: string[] }) =>
  fetchApi<string>("/capture", {
    method: "POST",
    body: JSON.stringify(opts || {}),
  });

import { useMutation, useQueryClient } from "@tanstack/react-query";

export const useCaptureSnapshot = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: captureSnapshot,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["executions"] });
    },
  });
};
