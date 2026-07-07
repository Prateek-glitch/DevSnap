import { fetchApi } from "./client";
import { useQuery } from "@tanstack/react-query";

export interface DoctorResult {
  healthScore: number;
  warnings: string[];
  criticalIssues: string[];
  recommendations: Array<{
    id: string;
    description: string;
    severity: string;
    targetComponent: string;
    actionType: string;
  }>;
}

export const runDoctor = () => fetchApi<DoctorResult>("/doctor", { method: "POST" });

export const useDoctor = () => {
  return useQuery({
    queryKey: ["doctor"],
    queryFn: runDoctor,
  });
};
