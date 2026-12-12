import { getHealth } from "@/lib/api";

export async function BackendStatus() {
  let ok = false;
  let detail = "";
  try {
    const health = await getHealth();
    ok = health.status === "ok";
    detail = ok ? "Connected" : `Unexpected status: ${health.status}`;
  } catch (err) {
    detail = err instanceof Error ? err.message : "Unknown error";
  }

  return (
    <div className="flex items-center gap-3 rounded-lg border border-black/10 px-4 py-3 dark:border-white/15">
      <span
        className={`h-2.5 w-2.5 rounded-full ${ok ? "bg-green-500" : "bg-red-500"}`}
      />
      <div>
        <p className="font-medium">Backend</p>
        <p className="text-sm text-zinc-600 dark:text-zinc-400">{detail}</p>
      </div>
    </div>
  );
}

export function BackendStatusFallback() {
  return (
    <div className="flex items-center gap-3 rounded-lg border border-black/10 px-4 py-3 dark:border-white/15">
      <span className="h-2.5 w-2.5 rounded-full bg-zinc-400" />
      <p className="text-sm text-zinc-600 dark:text-zinc-400">
        Checking backend…
      </p>
    </div>
  );
}
