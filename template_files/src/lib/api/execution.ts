import { fetchApi } from "./client";
import { useQuery } from "@tanstack/react-query";

export interface ExecutionRecord {
  id: string;
  type: string;
  status: "running" | "completed" | "failed" | "cancelled";
  startTime: string;
  endTime?: string;
  duration?: string;
  details?: Record<string, unknown>;
}

export const getExecutions = () => fetchApi<ExecutionRecord[]>("/executions");

export const useExecutions = () => {
  return useQuery({
    queryKey: ["executions"],
    queryFn: getExecutions,
  });
};
