"use client"
import { Card } from "@/components/Card"
import { Divider } from "@/components/Divider"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeaderCell,
  TableRoot,
  TableRow,
} from "@/components/Table"
import { useRestorePlans } from "@/lib/api/restore"

export default function RestorePage() {
  const { data: plans, isLoading, isError } = useRestorePlans()

  if (isLoading) {
    return <div className="p-8">Loading restore plans...</div>
  }

  if (isError) {
    return <div className="p-8 text-red-500">Failed to load restore plans.</div>
  }

  return (
    <main>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900 dark:text-gray-50">
            Restore
          </h1>
          <p className="text-gray-500 sm:text-sm/6 dark:text-gray-500">
            Manage restore plans and recovery operations.
          </p>
        </div>
      </div>
      <Divider />
      
      <div className="mt-8">
        <Card>
          <div className="mb-4">
            <h3 className="font-medium text-gray-900 dark:text-gray-50">
              Restore Plans
            </h3>
          </div>
          <TableRoot>
            <Table>
              <TableHead>
                <TableRow>
                  <TableHeaderCell>ID</TableHeaderCell>
                  <TableHeaderCell>Snapshot</TableHeaderCell>
                  <TableHeaderCell>Status</TableHeaderCell>
                  <TableHeaderCell>Steps</TableHeaderCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {plans?.map((plan) => (
                  <TableRow key={plan.id}>
                    <TableCell className="font-medium">{plan.id}</TableCell>
                    <TableCell>{plan.snapshotId}</TableCell>
                    <TableCell>
                      <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium capitalize ${
                        plan.status === 'completed' ? 'bg-green-100 text-green-800 dark:bg-green-800/20 dark:text-green-300' :
                        plan.status === 'in_progress' ? 'bg-blue-100 text-blue-800 dark:bg-blue-800/20 dark:text-blue-300' :
                        plan.status === 'pending' ? 'bg-gray-100 text-gray-800 dark:bg-gray-800/20 dark:text-gray-300' :
                        'bg-red-100 text-red-800 dark:bg-red-800/20 dark:text-red-300'
                      }`}>
                        {plan.status.replace("_", " ")}
                      </span>
                    </TableCell>
                    <TableCell>{plan.steps?.length || 0} steps</TableCell>
                  </TableRow>
                ))}
                {(!plans || plans.length === 0) && (
                  <TableRow>
                    <TableCell colSpan={4} className="text-center py-8 text-gray-500">
                      No restore plans found.
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          </TableRoot>
        </Card>
      </div>
    </main>
  )
}
