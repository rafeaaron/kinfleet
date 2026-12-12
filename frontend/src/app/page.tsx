import { Suspense } from "react";
import {
  BackendStatus,
  BackendStatusFallback,
} from "@/components/backend-status";

export default function Home() {
  return (
    <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col justify-center gap-8 px-8 py-24">
      <div>
        <h1 className="text-4xl font-semibold tracking-tight">Kinfleet</h1>
        <p className="mt-2 text-lg text-zinc-600 dark:text-zinc-400">
          Logistics and resource management, built on Odoo.
        </p>
      </div>
      <Suspense fallback={<BackendStatusFallback />}>
        <BackendStatus />
      </Suspense>
    </main>
  );
}
