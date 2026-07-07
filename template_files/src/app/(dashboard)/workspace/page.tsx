"use client"

import { Button } from "@/components/Button"
import { Card } from "@/components/Card"
import { CategoryBar } from "@/components/CategoryBar"
import { Divider } from "@/components/Divider"
import { LineChartSupport } from "@/components/LineChartSupport"
import { ProgressCircle } from "@/components/ProgressCircle"

import { DataTable } from "@/components/ui/data-table-support/DataTable"
import { columns } from "@/components/ui/data-table-support/columns"
import { RiAddLine } from "@remixicon/react"
import { useSnapshots, useCaptureSnapshot } from "@/lib/api/snapshot"
import { useExecutions } from "@/lib/api/execution"
import { useDoctor } from "@/lib/api/doctor"
import React from "react"

export default function SupportDashboard() {

  const { data: snapshots, isLoading: snapshotsLoading } = useSnapshots()
  const { data: doctorResult, isLoading: doctorLoading } = useDoctor()
  const { data: executions, isLoading: executionsLoading } = useExecutions()
  const { mutate: capture, isPending: isCapturing } = useCaptureSnapshot()

  const handleCapture = () => {
    capture({}, {
      onSuccess: () => alert("Capture started"),
      onError: (err) => alert("Failed to start capture: " + err.message)
    })
  }

  const totalSnapshots = snapshots?.length || 0
  const healthySnapshots = snapshots?.filter(s => s.status === 'healthy')?.length || 0
  const degradedSnapshots = snapshots?.filter(s => s.status === 'degraded')?.length || 0
  const errorSnapshots = snapshots?.filter(s => s.status === 'error')?.length || 0
  const syncPercentage = totalSnapshots > 0 ? (healthySnapshots / totalSnapshots) * 100 : 100
  const driftPercentage = 100 - syncPercentage

  const todayExecutions = executions?.filter(e => new Date(e.startTime).toDateString() === new Date().toDateString())?.length || 0
  const yesterdayExecutions = executions?.filter(e => {
      const yesterday = new Date();
      yesterday.setDate(yesterday.getDate() - 1);
      return new Date(e.startTime).toDateString() === yesterday.toDateString();
  })?.length || 0

  const isLoading = snapshotsLoading || doctorLoading || executionsLoading;

  if (isLoading) {
    return <div className="p-8">Loading...</div>
  }

  return (
    <main>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900 dark:text-gray-50">
            Workspace Overview
          </h1>
          <p className="text-gray-500 sm:text-sm/6 dark:text-gray-500">
            Real-time monitoring of machine health, snapshots, and recent executions.
          </p>
        </div>
        <Button
          onClick={handleCapture}
          disabled={isCapturing}
          className="flex items-center gap-2 text-base sm:text-sm"
        >
          {isCapturing ? "Capturing..." : "New Snapshot"}
          <RiAddLine className="-mr-0.5 size-5 shrink-0" aria-hidden="true" />
        </Button>

      </div>
      <Divider />
      <dl className="mt-8 grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">
        <Card>
          <dt className="text-sm font-medium text-gray-900 dark:text-gray-50">
            Total Snapshots
          </dt>
          <dd className="mt-1 text-3xl font-semibold text-gray-900 dark:text-gray-50">
            {totalSnapshots}
          </dd>
          <CategoryBar
            values={totalSnapshots > 0 ? [(healthySnapshots/totalSnapshots)*100, (degradedSnapshots/totalSnapshots)*100, (errorSnapshots/totalSnapshots)*100] : [100, 0, 0]}
            className="mt-6"
            colors={["blue", "lightGray", "red"]}
            showLabels={false}
          />
          <ul
            role="list"
            className="mt-4 flex flex-wrap gap-x-10 gap-y-4 text-sm"
          >
            <li>
              <span className="text-base font-semibold text-gray-900 dark:text-gray-50">
                {totalSnapshots > 0 ? Math.round((healthySnapshots/totalSnapshots)*100) : 0}%
              </span>
              <div className="flex items-center gap-2">
                <span
                  className="size-2.5 shrink-0 rounded-sm bg-blue-500 dark:bg-blue-500"
                  aria-hidden="true"
                />
                <span className="text-sm">Healthy</span>
              </div>
            </li>
            <li>
              <span className="text-base font-semibold text-gray-900 dark:text-gray-50">
                {totalSnapshots > 0 ? Math.round((degradedSnapshots/totalSnapshots)*100) : 0}%
              </span>
              <div className="flex items-center gap-2">
                <span
                  className="size-2.5 shrink-0 rounded-sm bg-gray-400 dark:bg-gray-600"
                  aria-hidden="true"
                />
                <span className="text-sm">Degraded</span>
              </div>
            </li>
            <li>
              <span className="text-base font-semibold text-gray-900 dark:text-gray-50">
                {totalSnapshots > 0 ? Math.round((errorSnapshots/totalSnapshots)*100) : 0}%
              </span>
              <div className="flex items-center gap-2">
                <span
                  className="size-2.5 shrink-0 rounded-sm bg-red-500 dark:bg-red-500"
                  aria-hidden="true"
                />
                <span className="text-sm">Corrupted</span>
              </div>
            </li>
          </ul>
        </Card>
        <Card>
          <dt className="text-sm font-medium text-gray-900 dark:text-gray-50">
            Machine Health
          </dt>
          <div className="mt-4 flex flex-nowrap items-center justify-between gap-y-4">
            <dd className="space-y-3">
              <div>
                <div className="flex items-center gap-2">
                  <span
                    className="size-2.5 shrink-0 rounded-sm bg-blue-500 dark:bg-blue-500"
                    aria-hidden="true"
                  />
                  <span className="text-sm">In Sync</span>
                </div>
                <span className="mt-1 block text-2xl font-semibold text-gray-900 dark:text-gray-50">
                  {syncPercentage.toFixed(1)}%
                </span>
              </div>
              <div>
                <div className="flex items-center gap-2">
                  <span
                    className="size-2.5 shrink-0 rounded-sm bg-red-500 dark:bg-red-500"
                    aria-hidden="true"
                  />
                  <span className="text-sm text-gray-900 dark:text-gray-50">
                    Drift Detected
                  </span>
                </div>
                <span className="mt-1 block text-2xl font-semibold text-gray-900 dark:text-gray-50">
                  {driftPercentage.toFixed(1)}%
                </span>
              </div>
            </dd>
            <ProgressCircle value={Math.round(syncPercentage)} radius={45} strokeWidth={7} />
          </div>
        </Card>
        <Card>
          <dt className="text-sm font-medium text-gray-900 dark:text-gray-50">
            Execution Timeline
          </dt>
          <div className="mt-4 flex items-center gap-x-8 gap-y-4">
            <dd className="space-y-3 whitespace-nowrap">
              <div>
                <div className="flex items-center gap-2">
                  <span
                    className="size-2.5 shrink-0 rounded-sm bg-blue-500 dark:bg-blue-500"
                    aria-hidden="true"
                  />
                  <span className="text-sm">Today</span>
                </div>
                <span className="mt-1 block text-2xl font-semibold text-gray-900 dark:text-gray-50">
                  {todayExecutions}
                </span>
              </div>
              <div>
                <div className="flex items-center gap-2">
                  <span
                    className="size-2.5 shrink-0 rounded-sm bg-gray-400 dark:bg-gray-600"
                    aria-hidden="true"
                  />
                  <span className="text-sm">Yesterday</span>
                </div>
                <span className="mt-1 block text-2xl font-semibold text-gray-900 dark:text-gray-50">
                  {yesterdayExecutions}
                </span>
              </div>
            </dd>
            <LineChartSupport
              className="h-28"
              data={[]}
              index="time"
              categories={["Today", "Yesterday"]}
              colors={["blue", "lightGray"]}
              showTooltip={false}
              valueFormatter={(number: number) =>
                Intl.NumberFormat("us").format(number).toString()
              }
              startEndOnly={true}
              showYAxis={false}
              showLegend={false}
            />
          </div>
        </Card>
      </dl>
      <DataTable data={doctorResult?.recommendations || []} columns={columns} />
    </main>
  )
}
