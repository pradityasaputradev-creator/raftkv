"use client";

import { useEffect, useState } from "react";

type NodeStatus = { id: number; state: string; term: number; commit: number };

const style: Record<string, string> = {
  leader: "border-emerald-400 bg-emerald-400/10 text-emerald-300",
  follower: "border-zinc-800 bg-zinc-900 text-zinc-400",
  candidate: "border-amber-400/60 bg-amber-400/10 text-amber-300",
  down: "border-red-500/60 bg-red-500/10 text-red-400",
};

export default function Home() {
  const [nodes, setNodes] = useState<NodeStatus[]>([]);
  const [key, setKey] = useState("status");
  const [value, setValue] = useState("aktif");
  const [log, setLog] = useState<string[]>([]);

  useEffect(() => {
    const load = () =>
      fetch("/api/status")
        .then((r) => r.json())
        .then(setNodes)
        .catch(() => setNodes([]));
    load();
    const timer = setInterval(load, 1000);
    return () => clearInterval(timer);
  }, []);

  async function send(op: "put" | "get" | "del") {
    let text: string;
    try {
      const res = await fetch("/api/kv", {
        method: "POST",
        body: JSON.stringify({ op, key, value }),
      });
      const data = await res.json();
      if (!res.ok) text = data.error;
      else if (op === "get") text = data.Found ? data.Value : "(tidak ada)";
      else text = "OK";
    } catch {
      text = "gagal menghubungi web server";
    }
    setLog((l) => [`${op} ${key}: ${text}`, ...l].slice(0, 8));
  }

  const leader = nodes.find((n) => n.state === "leader");
  const input = "rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 outline-none focus:border-emerald-400";
  const button = "rounded-lg border border-zinc-800 px-4 py-2 hover:border-emerald-400";

  return (
    <main className="min-h-screen bg-zinc-950 p-6 text-zinc-100">
      <div className="mx-auto max-w-4xl space-y-6">
        <header>
          <h1 className="text-3xl font-semibold tracking-tight">raftkv</h1>
          <p className="text-zinc-400">
            {leader ? `Node ${leader.id} memimpin` : "Belum ada leader"}
          </p>
        </header>

        <section className="grid gap-4 sm:grid-cols-3">
          {nodes.map((n) => (
            <div key={n.id} className={`rounded-xl border p-5 transition-colors duration-500 ${style[n.state]}`}>
              <div className="flex justify-between">
                <span className="font-medium text-zinc-100">Node {n.id}</span>
                <span className="text-sm">{n.state}</span>
              </div>
              <dl className="mt-4 grid grid-cols-2 gap-1 text-sm text-zinc-400">
                <dt>Term</dt>
                <dd className="text-right">{n.state === "down" ? "-" : n.term}</dd>
                <dt>Committed</dt>
                <dd className="text-right">{n.state === "down" ? "-" : n.commit}</dd>
              </dl>
            </div>
          ))}
        </section>

        <section className="space-y-3 rounded-xl border border-zinc-800 bg-zinc-900 p-5">
          <div className="flex flex-wrap gap-2">
            <input className={input} value={key} onChange={(e) => setKey(e.target.value)} placeholder="key" />
            <input className={input} value={value} onChange={(e) => setValue(e.target.value)} placeholder="value" />
            <button className={button} onClick={() => send("put")}>Put</button>
            <button className={button} onClick={() => send("get")}>Get</button>
            <button className={button} onClick={() => send("del")}>Delete</button>
          </div>
          <ul className="space-y-1 font-mono text-sm text-zinc-400">
            {log.map((line, i) => (
              <li key={i}>{line}</li>
            ))}
          </ul>
        </section>
      </div>
    </main>
  );
}
