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
import { usePlugins } from "@/lib/api/plugin"
import { RiSearchLine } from "@remixicon/react"
import { useState } from "react"

export default function PluginsPage() {
  const { data: plugins, isLoading, isError } = usePlugins()
  const [searchQuery, setSearchQuery] = useState("")

  if (isLoading) {
    return <div className="p-8">Loading plugins...</div>
  }

  if (isError) {
    return <div className="p-8 text-red-500">Failed to load plugins.</div>
  }

  const filteredPlugins = plugins?.filter(p => 
    p.name.toLowerCase().includes(searchQuery.toLowerCase()) || 
    (p.id || p.name).toLowerCase().includes(searchQuery.toLowerCase())
  ) || []

  return (
    <main>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900 dark:text-gray-50">
            Plugins
          </h1>
          <p className="text-gray-500 sm:text-sm/6 dark:text-gray-500">
            Manage installed plugins and their capabilities.
          </p>
        </div>
      </div>
      <Divider />
      
      <div className="mt-8">
        <Card>
          <div className="mb-4 flex items-center justify-between">
            <h3 className="font-medium text-gray-900 dark:text-gray-50">
              Installed Plugins
            </h3>
            <div className="flex items-center gap-2 rounded-md border border-gray-300 px-3 py-1.5 dark:border-gray-800">
              <RiSearchLine className="size-4 text-gray-400" />
              <input
                type="text"
                placeholder="Search plugins..."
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
                  <TableHeaderCell>Name</TableHeaderCell>
                  <TableHeaderCell>ID</TableHeaderCell>
                  <TableHeaderCell>Version</TableHeaderCell>
                  <TableHeaderCell>Status</TableHeaderCell>
                  <TableHeaderCell>Capabilities</TableHeaderCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {filteredPlugins.map((plugin) => (
                  <TableRow key={plugin.id || plugin.name}>
                    <TableCell className="font-medium">{plugin.name}</TableCell>
                    <TableCell>{plugin.id || plugin.name}</TableCell>
                    <TableCell>{plugin.version}</TableCell>
                    <TableCell>
                      <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium capitalize ${
                        (plugin.status || 'active') === 'active' ? 'bg-green-100 text-green-800 dark:bg-green-800/20 dark:text-green-300' :
                        (plugin.status || 'active') === 'inactive' ? 'bg-gray-100 text-gray-800 dark:bg-gray-800/20 dark:text-gray-300' :
                        'bg-red-100 text-red-800 dark:bg-red-800/20 dark:text-red-300'
                      }`}>
                        {plugin.status || 'active'}
                      </span>
                    </TableCell>
                    <TableCell>
                      <div className="flex gap-1 flex-wrap">
                        {plugin.capabilities?.map(cap => (
                           <span key={cap} className="inline-flex items-center rounded bg-gray-100 px-2 py-0.5 text-xs font-medium text-gray-800 dark:bg-gray-800 dark:text-gray-300">
                             {cap}
                           </span>
                        )) || (
                          <span className="text-gray-400 text-xs italic">Inherited</span>
                        )}
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
                {filteredPlugins.length === 0 && (
                  <TableRow>
                    <TableCell colSpan={5} className="text-center py-8 text-gray-500">
                      No plugins found.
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
