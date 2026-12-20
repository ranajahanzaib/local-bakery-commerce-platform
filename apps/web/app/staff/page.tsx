"use client";
import Link from "next/link";
import { useEffect, useState } from "react";
type Drop = { id: string; name: string; bakery: string };
export default function Staff() {
  const [drops, setDrops] = useState<Drop[] | null>(null);
  const [error, setError] = useState("");
  async function load() {
    const r = await fetch("/api/v1/staff/drops");
    if (r.ok) setDrops(await r.json());
  }
  useEffect(() => {
    load();
  }, []);
  async function login(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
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
    const d = await r.json();
    if (d.role !== "staff" && d.role !== "baker") {
      setError("Staff access required");
      return;
    }
    setError("");
    load();
  }
  return (
    <>
      <header>
        <Link className="brand" href="/">
          PorchLoaf.
        </Link>
        <Link href="/dashboard">Baker workspace</Link>
      </header>
      <main className="narrow">
        <div className="eyebrow">STAFF WORKSPACE</div>
        <h2>Preparation & pickups</h2>
        {drops === null ? (
          <form className="panel" onSubmit={login}>
            <label>
              Email
              <input name="email" type="email" required />
            </label>
            <label>
              Password
              <input name="password" type="password" required />
            </label>
            <button>Sign in</button>
          </form>
        ) : (
          drops.map((d) => (
            <section className="panel" key={d.id}>
              <div className="eyebrow">{d.bakery}</div>
              <h3>{d.name}</h3>
              <Link className="cardLink" href={"/dashboard/operations/" + d.id}>
                Open operations →
              </Link>
            </section>
          ))
        )}
        {error && <p role="alert">{error}</p>}
      </main>
    </>
  );
}
