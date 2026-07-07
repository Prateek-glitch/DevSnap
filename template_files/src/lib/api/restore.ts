import { fetchApi } from "./client";
import { useQuery } from "@tanstack/react-query";
import { ExecutionRecord } from "./execution";

export interface RestorePlan {
  id: string;
  snapshotId: string;
  status: "pending" | "in_progress" | "completed" | "failed";
  steps: {
    name: string;
    description: string;
    status: "pending" | "running" | "done" | "error";
  }[];
}

export const getRestorePlans = async (): Promise<RestorePlan[]> => {
  const executions = await fetchApi<ExecutionRecord[]>("/executions");
  const restores = executions.filter(e => e.type === "restore");
  
  return restores.map(r => ({
    id: r.id,
    snapshotId: r.details?.snapshot_id || "Unknown",
    status: r.status === "running" ? "in_progress" : r.status as RestorePlan["status"],
    steps: [] // Executions API doesn't expose granular steps currently
  }));
};

export const useRestorePlans = () => {
  return useQuery({
    queryKey: ["restore"],
    queryFn: getRestorePlans,
  });
};
