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
import { useDiffs } from "@/lib/api/diff"

export default function DiffPage() {
  const { data: diffs, isLoading, isError } = useDiffs()

  if (isLoading) {
    return <div className="p-8">Loading diffs...</div>
  }

  if (isError) {
    return <div className="p-8 text-red-500">Failed to load diffs.</div>
  }

  return (
    <main>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900 dark:text-gray-50">
            Diffs
          </h1>
          <p className="text-gray-500 sm:text-sm/6 dark:text-gray-500">
            View differences between snapshots or current environment.
          </p>
        </div>
      </div>
      <Divider />
      
      <div className="mt-8">
        <Card>
          <div className="mb-4">
            <h3 className="font-medium text-gray-900 dark:text-gray-50">
              Snapshot Comparisons
            </h3>
          </div>
          <TableRoot>
            <Table>
              <TableHead>
                <TableRow>
                  <TableHeaderCell>ID</TableHeaderCell>
                  <TableHeaderCell>Source Snapshot</TableHeaderCell>
                  <TableHeaderCell>Target Snapshot</TableHeaderCell>
                  <TableHeaderCell>Changes</TableHeaderCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {diffs?.map((diff) => (
                  <TableRow key={diff.id}>
                    <TableCell className="font-medium">{diff.id}</TableCell>
                    <TableCell>{diff.sourceSnapshotId}</TableCell>
                    <TableCell>{diff.targetSnapshotId}</TableCell>
                    <TableCell>{diff.differences?.length || 0} changes found</TableCell>
                  </TableRow>
                ))}
                {(!diffs || diffs.length === 0) && (
                  <TableRow>
                    <TableCell colSpan={4} className="text-center py-8 text-gray-500">
                      No differences found.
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
