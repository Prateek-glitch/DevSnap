import { fetchApi } from "./client";
import { useQuery } from "@tanstack/react-query";

export interface SystemHealth {
  status: "healthy" | "degraded" | "failing";
  components: Record<string, string>;
}

export const getHealth = () => fetchApi<SystemHealth>("/health");

export const useHealth = () => {
  return useQuery({
    queryKey: ["health"],
    queryFn: getHealth,
  });
};
