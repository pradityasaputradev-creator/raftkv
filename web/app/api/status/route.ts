import { connection } from "next/server";

export async function GET() {
  await connection();
  const nodes = await Promise.all(
    [1, 2, 3].map(async (id) => {
      try {
        const res = await fetch(`http://127.0.0.1:${8000 + id}/status`, {
          cache: "no-store",
          signal: AbortSignal.timeout(800),
        });
        return await res.json();
      } catch {
        return { id, state: "down", term: 0, commit: 0 };
      }
    }),
  );
  return Response.json(nodes);
}
