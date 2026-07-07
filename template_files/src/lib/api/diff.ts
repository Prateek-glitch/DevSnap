import { useQuery } from "@tanstack/react-query";

export interface DiffResult {
  id: string;
  sourceSnapshotId: string;
  targetSnapshotId: string;
  differences: {
    type: "added" | "removed" | "modified";
    path: string;
    description: string;
    severity: "low" | "medium" | "high";
  }[];
}

export const getDiffs = async (): Promise<DiffResult[]> => {
  return []; // Endpoint to list historical diffs not implemented on backend
};

export const useDiffs = () => {
  return useQuery({
    queryKey: ["diffs"],
    queryFn: getDiffs,
  });
};
