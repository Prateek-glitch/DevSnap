"use client"
import { Card } from "@/components/Card"
import { Divider } from "@/components/Divider"
import { ProgressCircle } from "@/components/ProgressCircle"
import { useDoctor } from "@/lib/api/doctor"
import { RiAlertLine, RiCheckLine, RiErrorWarningLine } from "@remixicon/react"

export default function DoctorPage() {
  const { data: doctorResult, isLoading, isError } = useDoctor()

  if (isLoading) {
    return <div className="p-8">Running Doctor diagnostics...</div>
  }

  if (isError) {
    return <div className="p-8 text-red-500">Failed to run Doctor diagnostics.</div>
  }

  const score = doctorResult?.healthScore || 0;

  return (
    <main>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900 dark:text-gray-50">
            Doctor
          </h1>
          <p className="text-gray-500 sm:text-sm/6 dark:text-gray-500">
            Diagnostics and environment drift detection.
          </p>
        </div>
      </div>
      <Divider />
      
      <div className="mt-8 grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">
        <Card className="flex items-center gap-6">
          <ProgressCircle value={score} radius={45} strokeWidth={6} variant={score > 80 ? "success" : score > 50 ? "warning" : "error"}>
            <span className="text-xl font-medium text-gray-900 dark:text-gray-50">{score}</span>
          </ProgressCircle>
          <div>
            <h3 className="text-sm font-medium text-gray-900 dark:text-gray-50">Overall Health</h3>
            <p className="text-sm text-gray-500 dark:text-gray-400">Score based on environment drift</p>
          </div>
        </Card>

        <Card>
          <div className="flex items-center gap-3">
            <div className="rounded-full bg-red-100 p-2 dark:bg-red-900/30">
              <RiAlertLine className="size-5 text-red-600 dark:text-red-400" />
            </div>
            <div>
              <h3 className="text-sm font-medium text-gray-900 dark:text-gray-50">Critical Issues</h3>
              <p className="text-2xl font-semibold text-gray-900 dark:text-gray-50">{doctorResult?.criticalIssues?.length || 0}</p>
            </div>
          </div>
        </Card>

        <Card>
          <div className="flex items-center gap-3">
            <div className="rounded-full bg-yellow-100 p-2 dark:bg-yellow-900/30">
              <RiErrorWarningLine className="size-5 text-yellow-600 dark:text-yellow-400" />
            </div>
            <div>
              <h3 className="text-sm font-medium text-gray-900 dark:text-gray-50">Warnings</h3>
              <p className="text-2xl font-semibold text-gray-900 dark:text-gray-50">{doctorResult?.warnings?.length || 0}</p>
            </div>
          </div>
        </Card>
      </div>

      <div className="mt-8 grid grid-cols-1 lg:grid-cols-2 gap-8">
        <div>
          <h2 className="text-lg font-medium text-gray-900 dark:text-gray-50 mb-4">Critical Issues & Warnings</h2>
          <Card className="space-y-4">
            {doctorResult?.criticalIssues?.length === 0 && doctorResult?.warnings?.length === 0 && (
               <div className="flex items-center gap-2 text-green-600 dark:text-green-400">
                  <RiCheckLine className="size-5" />
                  <span>No issues found. Environment is healthy.</span>
               </div>
            )}
            
            {doctorResult?.criticalIssues?.map((issue, idx) => (
              <div key={idx} className="flex items-start gap-3 rounded-lg border border-red-200 bg-red-50 p-3 dark:border-red-900/50 dark:bg-red-900/20">
                <RiAlertLine className="mt-0.5 size-5 shrink-0 text-red-600 dark:text-red-400" />
                <p className="text-sm text-red-800 dark:text-red-200">{issue}</p>
              </div>
            ))}

            {doctorResult?.warnings?.map((warning, idx) => (
              <div key={idx} className="flex items-start gap-3 rounded-lg border border-yellow-200 bg-yellow-50 p-3 dark:border-yellow-900/50 dark:bg-yellow-900/20">
                <RiErrorWarningLine className="mt-0.5 size-5 shrink-0 text-yellow-600 dark:text-yellow-400" />
                <p className="text-sm text-yellow-800 dark:text-yellow-200">{warning}</p>
              </div>
            ))}
          </Card>
        </div>

        <div>
          <h2 className="text-lg font-medium text-gray-900 dark:text-gray-50 mb-4">Recommendations</h2>
          <Card className="space-y-4">
            {doctorResult?.recommendations?.length === 0 ? (
               <p className="text-sm text-gray-500">No recommendations at this time.</p>
            ) : (
               doctorResult?.recommendations?.map(rec => (
                 <div key={rec.id} className="rounded-lg border border-gray-200 p-4 dark:border-gray-800">
                    <div className="flex items-center justify-between">
                       <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium capitalize ${
                          rec.severity === 'high' ? 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-300' :
                          rec.severity === 'medium' ? 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-300' :
                          'bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-300'
                       }`}>{rec.severity}</span>
                       <span className="text-xs text-gray-500">{rec.actionType}</span>
                    </div>
                    <p className="mt-3 text-sm font-medium text-gray-900 dark:text-gray-50">{rec.description}</p>
                    <p className="mt-1 text-xs text-gray-500">Target: {rec.targetComponent}</p>
                 </div>
               ))
            )}
          </Card>
        </div>
      </div>
    </main>
  )
}
