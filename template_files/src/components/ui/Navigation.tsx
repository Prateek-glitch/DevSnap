"use client"

import { TabNavigation, TabNavigationLink } from "@/components/TabNavigation"
import Link from "next/link"
import { Notifications } from "./Notifications"

import { usePathname } from "next/navigation"
import { Logo } from "../../../public/Logo"
import { DropdownUserProfile } from "./UserProfile"

function Navigation() {
  const pathname = usePathname()
  return (
    <div className="shadow-s sticky top-0 z-20 bg-white dark:bg-gray-950">
      <div className="mx-auto flex max-w-7xl items-center justify-between px-4 sm:px-6 pt-3">
        <div>
          <span className="sr-only">Your Company</span>
          <Logo className="h-6" />
        </div>
        <div className="flex h-[42px] flex-nowrap gap-1">
          <Notifications />
          <DropdownUserProfile />
        </div>
      </div>
      <TabNavigation className="mt-5">
        <div className="mx-auto flex w-full max-w-7xl items-center px-6 overflow-x-auto whitespace-nowrap">
          <TabNavigationLink className="inline-flex gap-2" asChild active={pathname === "/workspace"}>
            <Link href="/workspace">Workspace</Link>
          </TabNavigationLink>
          <TabNavigationLink className="inline-flex gap-2" asChild active={pathname === "/snapshots"}>
            <Link href="/snapshots">Snapshots</Link>
          </TabNavigationLink>
          <TabNavigationLink className="inline-flex gap-2" asChild active={pathname === "/doctor"}>
            <Link href="/doctor">Doctor</Link>
          </TabNavigationLink>
          <TabNavigationLink className="inline-flex gap-2" asChild active={pathname === "/diff"}>
            <Link href="/diff">Diff</Link>
          </TabNavigationLink>
          <TabNavigationLink className="inline-flex gap-2" asChild active={pathname === "/restore"}>
            <Link href="/restore">Restore</Link>
          </TabNavigationLink>
          <TabNavigationLink className="inline-flex gap-2" asChild active={pathname === "/executions"}>
            <Link href="/executions">Executions</Link>
          </TabNavigationLink>
          <TabNavigationLink className="inline-flex gap-2" asChild active={pathname === "/recovery"}>
            <Link href="/recovery">Recovery</Link>
          </TabNavigationLink>
          <TabNavigationLink className="inline-flex gap-2" asChild active={pathname === "/plugins"}>
            <Link href="/plugins">Plugins</Link>
          </TabNavigationLink>
          <TabNavigationLink className="inline-flex gap-2" asChild active={pathname === "/settings"}>
            <Link href="/settings">Settings</Link>
          </TabNavigationLink>
        </div>
      </TabNavigation>
    </div>
  )
}

export { Navigation }
