export async function POST(req: Request) {
  const body = await req.text();
  for (const port of [8001, 8002, 8003]) {
    try {
      const res = await fetch(`http://127.0.0.1:${port}`, {
        method: "POST",
        body,
        signal: AbortSignal.timeout(3000),
      });
      if (res.status === 421) continue; // bukan leader
      if (!res.ok) return Response.json({ error: await res.text() }, { status: res.status });
      return Response.json(await res.json());
    } catch (e) {
      if (e instanceof Error && e.name === "TimeoutError") {
        return Response.json({ error: "timeout, hasil belum pasti" }, { status: 504 });
      }
    }
  }
  return Response.json({ error: "leader tidak ditemukan" }, { status: 503 });
}
