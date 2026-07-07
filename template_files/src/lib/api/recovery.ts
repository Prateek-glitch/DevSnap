import { useQuery } from "@tanstack/react-query";

export interface RecoveryJournal {
  id: string;
  executionId: string;
  status: "active" | "completed" | "rolled_back";
  entries: {
    timestamp: string;
    action: string;
    status: string;
  }[];
}

export const getRecoveryJournals = async (): Promise<RecoveryJournal[]> => {
  return []; // Endpoint not implemented on backend
};

export const useRecoveryJournals = () => {
  return useQuery({
    queryKey: ["recovery"],
    queryFn: getRecoveryJournals,
  });
};
