import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";

export interface Settings {
  autoCapture: boolean;
  retentionDays: number;
  theme: "light" | "dark" | "system";
}

let mockSettings: Settings = {
  autoCapture: true,
  retentionDays: 30,
  theme: "system",
};

export const getSettings = async (): Promise<Settings> => {
  return { ...mockSettings };
};

export const updateSettings = async (settings: Partial<Settings>): Promise<Settings> => {
  mockSettings = { ...mockSettings, ...settings };
  return { ...mockSettings };
};

export const useSettings = () => {
  return useQuery({
    queryKey: ["settings"],
    queryFn: getSettings,
  });
};

export const useUpdateSettings = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: updateSettings,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["settings"] });
    },
  });
};
