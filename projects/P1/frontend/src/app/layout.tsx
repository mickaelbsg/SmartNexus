
import type { Metadata } from "next";
import { Inter as FontSans } from "next/font/google";
import "./globals.css";

import { cn } from "@/lib/utils";
import { ThemeProvider } from "@/components/theme-provider";
import { Toaster } from "@/components/ui/toaster";
import { QueryClientProvider } from "@tanstack/react-query";
import { queryClient } from "@/lib/api";

const fontSans = FontSans({
  subsets: ["latin"],
  variable: "--font-sans",
});

export const metadata: Metadata = {
  title: "SmartNexus Core",
  description: "Employee Management System",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" suppressHydrationWarning>
      <head>
        {/* Dark Mode Premium specific styles, if any are needed outside Tailwind */}
        <style>{`
          html.dark {
            /* Example: Custom scrollbar styles for dark mode */
            scrollbar-color: #4a4a4a #1a1a1a;
          }
          html.dark ::-webkit-scrollbar {
            width: 8px;
            height: 8px;
          }
          html.dark ::-webkit-scrollbar-track {
            background: #1a1a1a;
          }
          html.dark ::-webkit-scrollbar-thumb {
            background-color: #4a4a4a;
            border-radius: 4px;
            border: 2px solid #1a1a1a;
          }
        `}</style>
      </head>
      <body
        className={cn(
          "min-h-screen bg-background font-sans antialiased",
          fontSans.variable
        )}
      >
        <QueryClientProvider client={queryClient}>
          <ThemeProvider
            attribute="class"
            defaultTheme="dark"
            enableSystem
            disableTransitionOnChange
          >
            {children}
            <Toaster />
          </ThemeProvider>
        </QueryClientProvider>
      </body>
    </html>
  );
}
