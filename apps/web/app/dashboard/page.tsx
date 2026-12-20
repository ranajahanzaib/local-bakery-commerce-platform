"use client";
import { Button } from "@/components/ui/button";
import { formatMoney } from "@/lib/money";
import Link from "next/link";
import { useState } from "react";
import CapacityChart from "./capacity-chart";
import Manage from "./manage";
type Row = {
  id: string;
  bakery: string;
  name: string;
  bakeAt: string;
  cutoff: string;
  capacity: number;
  reserved: number;
  revenue: number;
  orders: number;
};
export default function Dashboard() {
  const [editing, setEditing] = useState("");
  const [register, setRegister] = useState(false);
  const [rows, setRows] = useState<Row[] | null>(null);
  const [error, setError] = useState("");
  async function login(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    if (register) {
      const a = await fetch("/api/v1/register", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          email: f.get("email"),
          password: f.get("password"),
        }),
      });
      if (!a.ok) {
        setError(
          "Registration failed. Use a unique email and a password of at least 12 characters.",
        );
        return;
      }
    }
    const r = await fetch("/api/v1/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        email: f.get("email"),
        password: f.get("password"),
      }),
    });
    if (!r.ok) {
      setError("Invalid credentials");
      return;
    }
    const d = await fetch("/api/v1/dashboard");
    if (!d.ok) {
      setError("Baker access required");
      return;
    }
    setRows(await d.json());
    setError("");
  }
  async function update(e: React.FormEvent<HTMLFormElement>, id: string) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const r = await fetch("/api/v1/bake-drops/" + id, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        name: f.get("name"),
        capacity: Number(f.get("capacity")),
        cutoff: new Date(String(f.get("cutoff"))).toISOString(),
      }),
    });
    if (!r.ok) {
      setError((await r.json()).error);
      return;
    }
    const d = await fetch("/api/v1/dashboard");
    setRows(await d.json());
    setEditing("");
    setError("");
  }
  async function cancel(id: string) {
    if (!confirm("Cancel this bake drop and queue applicable refunds?")) return;
    const r = await fetch("/api/v1/bake-drops/" + id + "/cancel", {
      method: "POST",
    });
    if (!r.ok) {
      setError((await r.json()).error);
      return;
    }
    const d = await fetch("/api/v1/dashboard");
    setRows(await d.json());
    setEditing("");
  }
  function localTime(iso: string) {
    const d = new Date(iso);
    return new Date(d.getTime() - d.getTimezoneOffset() * 60000)
      .toISOString()
      .slice(0, 16);
  }
  return (
    <>
      <header>
        <Link className="brand" href="/">
          PorchLoaf.
        </Link>
        <Link href="/">Marketplace</Link>
      </header>
      <main className="narrow">
        <div className="eyebrow">BAKER WORKSPACE</div>
        <h2>Next bake overview</h2>
        <Link className="cardLink" href="/dashboard/analytics">
          Sales analytics →
        </Link>
        <nav className="metrics">
          {[
            "calendar",
            "drops",
            "products",
            "recipes",
            "orders",
            "production",
            "pickups",
            "waitlist",
            "labels",
            "compliance",
            "customers",
            "settings",
          ].map((s) => (
            <Link className="cardLink" key={s} href={"/dashboard/" + s}>
              {s}
            </Link>
          ))}
        </nav>
        {rows === null ? (
          <form className="panel" onSubmit={login}>
            <h3>{register ? "Create baker account" : "Sign in"}</h3>
            <label>
              Email
              <input name="email" type="email" required />
            </label>
            <label>
              Password
              <input name="password" type="password" required />
            </label>
            <Button>{register ? "Create account" : "Sign in"}</Button>{" "}
            <Button type="button" onClick={() => setRegister(!register)}>
              {register ? "Sign in instead" : "Create account"}
            </Button>
            <p>Local demo: baker@porchloaf.test / porchloaf-demo</p>
          </form>
        ) : (
          rows.map((r, i) => (
            <section className="panel" key={i}>
              <div className="eyebrow">{r.bakery}</div>
              <h3>{r.name}</h3>
              <p>{new Date(r.bakeAt).toLocaleString()}</p>
              <div className="metrics">
                <div>
                  Reserved
                  <strong>
                    {r.reserved} / {r.capacity}
                  </strong>
                </div>
                <div>
                  Revenue<strong>{formatMoney(r.revenue)}</strong>
                </div>
                <div>
                  Orders<strong>{r.orders}</strong>
                </div>
              </div>
              <CapacityChart reserved={r.reserved} capacity={r.capacity} />
              <p>Cutoff {new Date(r.cutoff).toLocaleString()}</p>
              <button
                type="button"
                onClick={() => setEditing(editing === r.id ? "" : r.id)}
              >
                Edit drop
              </button>
              {editing === r.id && (
                <form onSubmit={(e) => update(e, r.id)}>
                  <label>
                    Name
                    <input name="name" defaultValue={r.name} required />
                  </label>
                  <label>
                    Capacity
                    <input
                      name="capacity"
                      type="number"
                      min="1"
                      defaultValue={r.capacity}
                      required
                    />
                  </label>
                  <label>
                    Cutoff
                    <input
                      name="cutoff"
                      type="datetime-local"
                      defaultValue={localTime(r.cutoff)}
                      required
                    />
                  </label>
                  <button>Save changes</button>{" "}
                  <button type="button" onClick={() => cancel(r.id)}>
                    Cancel drop
                  </button>
                </form>
              )}
              <Link className="cardLink" href={`/dashboard/operations/${r.id}`}>
                Production & pickups →
              </Link>
            </section>
          ))
        )}
        {rows !== null && <Manage />}
        {error && <p role="alert">{error}</p>}
      </main>
    </>
  );
}
