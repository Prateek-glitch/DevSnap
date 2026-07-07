"use client"
import { Button } from "@/components/Button"
import { Card } from "@/components/Card"
import { Divider } from "@/components/Divider"
import { Input } from "@/components/Input"
import { Label } from "@/components/Label"
import { useSettings, useUpdateSettings } from "@/lib/api/settings"
import { useState, useEffect } from "react"

export default function SettingsPage() {
  const { data: settings, isLoading, isError } = useSettings()
  const updateSettings = useUpdateSettings()
  const [retentionDays, setRetentionDays] = useState(30)
  const [theme, setTheme] = useState("system")

  useEffect(() => {
    if (settings) {
      setRetentionDays(settings.retentionDays || 30)
      setTheme(settings.theme || "system")
    }
  }, [settings])

  if (isLoading) {
    return <div className="p-8">Loading settings...</div>
  }

  if (isError) {
    return <div className="p-8 text-red-500">Failed to load settings.</div>
  }

  const handleSave = () => {
    updateSettings.mutate({
      retentionDays: Number(retentionDays),
      theme: theme as "light" | "dark" | "system",
    })
  }

  return (
    <main>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900 dark:text-gray-50">
            Settings
          </h1>
          <p className="text-gray-500 sm:text-sm/6 dark:text-gray-500">
            Manage application preferences and environment settings.
          </p>
        </div>
      </div>
      <Divider />
      
      <div className="mt-8 max-w-2xl">
        <Card>
          <div className="space-y-6">
            <div>
              <h3 className="text-lg font-medium text-gray-900 dark:text-gray-50">General</h3>
              <p className="mt-1 text-sm text-gray-500">Update your DevSnap preferences.</p>
            </div>
            
            <div className="space-y-4">
              <div className="grid w-full items-center gap-1.5">
                <Label htmlFor="retentionDays">Snapshot Retention (Days)</Label>
                <Input 
                   type="number" 
                   id="retentionDays" 
                   value={retentionDays} 
                   onChange={(e) => setRetentionDays(parseInt(e.target.value))} 
                />
              </div>

              <div className="grid w-full items-center gap-1.5">
                <Label htmlFor="theme">Theme</Label>
                <select 
                   id="theme" 
                   value={theme}
                   onChange={(e) => setTheme(e.target.value)}
                   className="flex h-10 w-full items-center justify-between rounded-md border border-gray-300 bg-white px-3 py-2 text-sm shadow-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500 dark:border-gray-800 dark:bg-gray-950 dark:text-gray-50"
                >
                   <option value="light">Light</option>
                   <option value="dark">Dark</option>
                   <option value="system">System</option>
                </select>
              </div>
            </div>

            <div className="pt-4 flex justify-end">
              <Button onClick={handleSave} disabled={updateSettings.isPending}>
                 {updateSettings.isPending ? "Saving..." : "Save Settings"}
              </Button>
            </div>
          </div>
        </Card>
      </div>
    </main>
  )
}
