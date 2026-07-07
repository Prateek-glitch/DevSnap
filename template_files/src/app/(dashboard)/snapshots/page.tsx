"use client"
import { Button } from "@/components/Button"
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
import { useSnapshots, useCaptureSnapshot } from "@/lib/api/snapshot"
import { RiAddLine, RiDeleteBinLine, RiSearchLine } from "@remixicon/react"
import { useState } from "react"

export default function SnapshotsPage() {
  const { data: snapshots, isLoading, isError } = useSnapshots()
  const [searchQuery, setSearchQuery] = useState("")
  const { mutate: capture, isPending: isCapturing } = useCaptureSnapshot()

  const handleCapture = () => {
    capture({}, {
      onSuccess: () => alert("Capture started"),
      onError: (err) => alert("Failed to start capture: " + err.message)
    })
  }

  if (isLoading) {
    return <div className="p-8">Loading snapshots...</div>
  }

  if (isError) {
    return <div className="p-8 text-red-500">Failed to load snapshots.</div>
  }

  const filteredSnapshots = snapshots?.filter(s => 
    s.id.toLowerCase().includes(searchQuery.toLowerCase()) || 
    s.status.toLowerCase().includes(searchQuery.toLowerCase())
  ) || []

  return (
    <main>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900 dark:text-gray-50">
            Snapshots
          </h1>
          <p className="text-gray-500 sm:text-sm/6 dark:text-gray-500">
            Manage your environment snapshots. Verify, compare, or restore your workstation state.
          </p>
        </div>
        <Button onClick={handleCapture} disabled={isCapturing} className="flex items-center gap-2 text-base sm:text-sm">
          {isCapturing ? "Capturing..." : "Capture Snapshot"}
          <RiAddLine className="-mr-0.5 size-5 shrink-0" aria-hidden="true" />
        </Button>
      </div>
      <Divider />
      
      <div className="mt-8">
        <Card>
          <div className="mb-4 flex items-center justify-between">
            <h3 className="font-medium text-gray-900 dark:text-gray-50">
              All Snapshots
            </h3>
            <div className="flex items-center gap-2 rounded-md border border-gray-300 px-3 py-1.5 dark:border-gray-800">
              <RiSearchLine className="size-4 text-gray-400" />
              <input
                type="text"
                placeholder="Search snapshots..."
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
                  <TableHeaderCell>Timestamp</TableHeaderCell>
                  <TableHeaderCell>Status</TableHeaderCell>
                  <TableHeaderCell>Size</TableHeaderCell>
                  <TableHeaderCell className="text-right">Actions</TableHeaderCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {filteredSnapshots.map((snapshot) => (
                  <TableRow key={snapshot.id}>
                    <TableCell className="font-medium">{snapshot.id}</TableCell>
                    <TableCell>{new Date(snapshot.timestamp).toLocaleString()}</TableCell>
                    <TableCell>
                      <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium capitalize ${
                        snapshot.status === 'healthy' ? 'bg-green-100 text-green-800 dark:bg-green-800/20 dark:text-green-300' :
                        snapshot.status === 'degraded' ? 'bg-yellow-100 text-yellow-800 dark:bg-yellow-800/20 dark:text-yellow-300' :
                        'bg-red-100 text-red-800 dark:bg-red-800/20 dark:text-red-300'
                      }`}>
                        {snapshot.status}
                      </span>
                    </TableCell>
                    <TableCell>{(snapshot.size_bytes / 1024 / 1024).toFixed(2)} MB</TableCell>
                    <TableCell className="text-right flex items-center justify-end gap-2">
                       <Button variant="secondary" className="px-2 py-1 text-xs">Verify</Button>
                       <Button variant="secondary" className="px-2 py-1 text-xs">Restore</Button>
                       <Button variant="light" className="px-2 py-1 text-xs text-red-500 hover:text-red-700">
                         <RiDeleteBinLine className="size-4" />
                       </Button>
                    </TableCell>
                  </TableRow>
                ))}
                {filteredSnapshots.length === 0 && (
                  <TableRow>
                    <TableCell colSpan={5} className="text-center py-8 text-gray-500">
                      No snapshots found.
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
