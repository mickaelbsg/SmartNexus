
import Dashboard from "@/components/custom/dashboard";

export default function HomePage() {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center p-8 bg-background text-foreground">
      <div className="z-10 w-full max-w-7xl items-center justify-between font-mono text-sm lg:flex">
        <h1 className="text-4xl font-bold mb-8 text-primary">SmartNexus Core</h1>
      </div>
      <Dashboard />
    </main>
  );
}
