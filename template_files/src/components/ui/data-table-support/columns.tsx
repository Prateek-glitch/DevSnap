import { Badge } from "@/components/Badge"
import { cx } from "@/lib/utils"
import {
  RiAlarmWarningLine,
  RiFileCheckLine,
  RiFileListLine,
  RiFolderReduceLine,
} from "@remixicon/react"
import { ColumnDef } from "@tanstack/react-table"

const typeIconMapping: Record<string, React.ElementType> = {
  "configure": RiFolderReduceLine,
  "install": RiFileListLine,
  "remove": RiFileCheckLine,
  "alert": RiAlarmWarningLine,
}

export interface DoctorRecommendation {
  id?: string;
  description: string;
  severity: string;
  targetComponent: string;
  actionType: string;
}

export const columns = [
  {
    header: "Recommendation",
    accessorKey: "description",
    meta: {
      className: "text-left",
      cell: "font-medium text-gray-900 dark:text-gray-50",
    },
  },
  {
    header: "Target Component",
    accessorKey: "targetComponent",
    meta: {
      className: "text-left",
      cell: "font-medium",
    },
  },
  {
    header: "Action Type",
    accessorKey: "actionType",
    meta: {
      className: "text-left",
    },
    cell: ({ row }) => {
      const Icon = typeIconMapping[row.original.actionType]
      return (
        <div className="flex items-center gap-2">
          {Icon && <Icon className="size-4 shrink-0" aria-hidden="true" />}
          <span className="capitalize">
            {row.original.actionType || "Unknown"}
          </span>
        </div>
      )
    },
  },
  {
    header: "Severity",
    accessorKey: "severity",
    meta: {
      className: "text-left",
    },
    cell: ({ row }) => (
      <Badge
        variant="neutral"
        className="gap-1.5 font-normal capitalize text-gray-700 dark:text-gray-300"
      >
        <span
          className={cx(
            "size-2 shrink-0 rounded-sm",
            "bg-gray-500 dark:bg-gray-500",
            {
              "bg-emerald-600 dark:bg-emerald-400":
                row.original.severity === "low",
            },
            {
              "bg-orange-500 dark:bg-orange-500":
                row.original.severity === "medium",
            },
            {
              "bg-red-500 dark:bg-red-500":
                row.original.severity === "high",
            },
          )}
          aria-hidden="true"
        />
        {row.original.severity}
      </Badge>
    ),
  },
] as ColumnDef<DoctorRecommendation>[]
