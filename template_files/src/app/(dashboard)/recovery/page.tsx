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
import { useRecoveryJournals } from "@/lib/api/recovery"

export default function RecoveryPage() {
  const { data: journals, isLoading, isError } = useRecoveryJournals()

  if (isLoading) {
    return <div className="p-8">Loading recovery journals...</div>
  }

  if (isError) {
    return <div className="p-8 text-red-500">Failed to load recovery journals.</div>
  }

  return (
    <main>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900 dark:text-gray-50">
            Recovery
          </h1>
          <p className="text-gray-500 sm:text-sm/6 dark:text-gray-500">
            View execution journals and rollback states.
          </p>
        </div>
      </div>
      <Divider />
      
      <div className="mt-8">
        <Card>
          <div className="mb-4">
            <h3 className="font-medium text-gray-900 dark:text-gray-50">
              Recovery Journals
            </h3>
          </div>
          <TableRoot>
            <Table>
              <TableHead>
                <TableRow>
                  <TableHeaderCell>ID</TableHeaderCell>
                  <TableHeaderCell>Execution ID</TableHeaderCell>
                  <TableHeaderCell>Status</TableHeaderCell>
                  <TableHeaderCell>Entries</TableHeaderCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {journals?.map((journal) => (
                  <TableRow key={journal.id}>
                    <TableCell className="font-medium">{journal.id}</TableCell>
                    <TableCell>{journal.executionId}</TableCell>
                    <TableCell>
                      <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium capitalize ${
                        journal.status === 'completed' ? 'bg-green-100 text-green-800 dark:bg-green-800/20 dark:text-green-300' :
                        journal.status === 'active' ? 'bg-blue-100 text-blue-800 dark:bg-blue-800/20 dark:text-blue-300' :
                        journal.status === 'rolled_back' ? 'bg-gray-100 text-gray-800 dark:bg-gray-800/20 dark:text-gray-300' :
                        'bg-red-100 text-red-800 dark:bg-red-800/20 dark:text-red-300'
                      }`}>
                        {journal.status.replace("_", " ")}
                      </span>
                    </TableCell>
                    <TableCell>{journal.entries?.length || 0} entries</TableCell>
                  </TableRow>
                ))}
                {(!journals || journals.length === 0) && (
                  <TableRow>
                    <TableCell colSpan={4} className="text-center py-8 text-gray-500">
                      No recovery journals found.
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
