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
import { useExecutions } from "@/lib/api/execution"
import { RiSearchLine } from "@remixicon/react"
import { useState } from "react"

export default function ExecutionsPage() {
  const { data: executions, isLoading, isError } = useExecutions()
  const [searchQuery, setSearchQuery] = useState("")

  if (isLoading) {
    return <div className="p-8">Loading executions...</div>
  }

  if (isError) {
    return <div className="p-8 text-red-500">Failed to load executions.</div>
  }

  const filteredExecutions = executions?.filter(e => 
    e.id.toLowerCase().includes(searchQuery.toLowerCase()) || 
    e.type.toLowerCase().includes(searchQuery.toLowerCase()) ||
    e.status.toLowerCase().includes(searchQuery.toLowerCase())
  ) || []

  return (
    <main>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900 dark:text-gray-50">
            Executions
          </h1>
          <p className="text-gray-500 sm:text-sm/6 dark:text-gray-500">
            View the history of captures, restores, verifications, and plugin executions.
          </p>
        </div>
      </div>
      <Divider />
      
      <div className="mt-8">
        <Card>
          <div className="mb-4 flex items-center justify-between">
            <h3 className="font-medium text-gray-900 dark:text-gray-50">
              Execution History
            </h3>
            <div className="flex items-center gap-2 rounded-md border border-gray-300 px-3 py-1.5 dark:border-gray-800">
              <RiSearchLine className="size-4 text-gray-400" />
              <input
                type="text"
                placeholder="Search executions..."
                className="border-none bg-transparent p-0 text-sm focus:ring-0"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
              />
            </div>
          </div>
          <TableRoot>
            <Table>
              <TableHead>
                <TableRow>
                  <TableHeaderCell>ID</TableHeaderCell>
                  <TableHeaderCell>Type</TableHeaderCell>
                  <TableHeaderCell>Status</TableHeaderCell>
                  <TableHeaderCell>Started</TableHeaderCell>
                  <TableHeaderCell>Duration</TableHeaderCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {filteredExecutions.map((execution) => (
                  <TableRow key={execution.id}>
                    <TableCell className="font-medium">{execution.id}</TableCell>
                    <TableCell className="capitalize">{execution.type}</TableCell>
                    <TableCell>
                      <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium capitalize ${
                        execution.status === 'completed' ? 'bg-green-100 text-green-800 dark:bg-green-800/20 dark:text-green-300' :
                        execution.status === 'running' ? 'bg-blue-100 text-blue-800 dark:bg-blue-800/20 dark:text-blue-300' :
                        execution.status === 'cancelled' ? 'bg-gray-100 text-gray-800 dark:bg-gray-800/20 dark:text-gray-300' :
                        'bg-red-100 text-red-800 dark:bg-red-800/20 dark:text-red-300'
                      }`}>
                        {execution.status}
                      </span>
                    </TableCell>
                    <TableCell>{new Date(execution.startTime).toLocaleString()}</TableCell>
                    <TableCell>{execution.duration || '-'}</TableCell>
                  </TableRow>
                ))}
                {filteredExecutions.length === 0 && (
                  <TableRow>
                    <TableCell colSpan={5} className="text-center py-8 text-gray-500">
                      No executions found.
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
