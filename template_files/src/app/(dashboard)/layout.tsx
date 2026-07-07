import { Providers } from "../providers"
import { Navigation } from "@/components/ui/Navigation"

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode
}>) {
  return (
    <Providers>
      <div>
        <Navigation />
        <div className="mx-auto max-w-7xl px-4 py-10 sm:px-6">{children}</div>
      </div>
    </Providers>
  )
}
