import { fetchApi } from "./client";
import { useQuery } from "@tanstack/react-query";

export interface Plugin {
  id?: string;
  name: string;
  version: string;
  status?: "active" | "inactive" | "error";
  capabilities?: string[];
  description?: string;
  category?: string;
}

export const getPlugins = () => fetchApi<Plugin[]>("/plugins");

export const usePlugins = () => {
  return useQuery({
    queryKey: ["plugins"],
    queryFn: getPlugins,
  });
};
