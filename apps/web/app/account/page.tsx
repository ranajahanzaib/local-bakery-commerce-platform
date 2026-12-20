"use client";
import { formatMoney } from "@/lib/money";
import Link from "next/link";
import { useEffect, useState } from "react";
type Order = {
  id: string;
  bakery: string;
  status: string;
  total: number;
  pickup: string;
};
export default function Account() {
  const [orders, setOrders] = useState<Order[] | null>(null);
  const [favorites, setFavorites] = useState<string[]>([]);
  const [register, setRegister] = useState(false);
  const [error, setError] = useState("");
  function load() {
    fetch("/api/v1/account").then(async (r) => {
      if (!r.ok) return;
      setOrders((await r.json()).orders);
      const f = await fetch("/api/v1/favorites");
      setFavorites(await f.json());
    });
  }
  useEffect(load, []);
  async function login(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const body = JSON.stringify({
      email: f.get("email"),
      password: f.get("password"),
    });
    const post = (url: string) =>
      fetch("/api/v1/" + url, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body,
      });
    if (register) {
      const r = await post("customer-register");
      if (!r.ok) {
        setError("Account creation failed.");
        return;
      }
    }
    const r = await post("login");
    if (!r.ok) {
      setError("Invalid credentials");
      return;
    }
    const data = await r.json();
    if (data.role !== "customer") {
      setError("Customer account required.");
      return;
    }
    setError("");
    load();
  }
  async function deleteAccount() {
    if (!confirm("Delete your account? Business records may be retained."))
      return;
    const r = await fetch("/api/v1/account/delete", { method: "POST" });
    if (r.ok) {
      setOrders(null);
      setFavorites([]);
      setError("Account deleted.");
    } else setError((await r.json()).error);
  }
  async function exportAccount() {
    const r = await fetch("/api/v1/account/export");
    if (!r.ok) {
      setError("Export failed.");
      return;
    }
    const url = URL.createObjectURL(await r.blob());
    const a = document.createElement("a");
    a.href = url;
    a.download = "account.json";
    a.click();
    URL.revokeObjectURL(url);
  }
  async function remove(id: string) {
    await fetch("/api/v1/favorites/" + id, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ remove: true }),
    });
    load();
  }
  async function review(e: React.FormEvent<HTMLFormElement>, id: string) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const r = await fetch("/api/v1/reviews/" + id, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        rating: Number(f.get("rating")),
        body: f.get("body"),
      }),
    });
    setError(r.ok ? "Review saved." : (await r.json()).error);
  }
  return (
    <>
      <header>
        <Link className="brand" href="/">
          PorchLoaf.
        </Link>
        <Link href="/marketplace">Marketplace</Link>
      </header>
      <main className="narrow">
        <div className="eyebrow">CUSTOMER ACCOUNT</div>
        <h2>Your orders</h2>
        {orders === null ? (
          <form className="panel" onSubmit={login}>
            <h3>{register ? "Create account" : "Sign in"}</h3>
            <label>
              Email
              <input name="email" type="email" required />
            </label>
            <label>
              Password
              <input name="password" type="password" minLength={12} required />
            </label>
            <button>{register ? "Create account" : "Sign in"}</button>{" "}
            <button type="button" onClick={() => setRegister(!register)}>
              {register ? "Sign in instead" : "Create account"}
            </button>
          </form>
        ) : (
          <>
            {orders.map((o) => (
              <section className="panel" key={o.id}>
                <h3>{o.bakery}</h3>
                <p>
                  {o.status} · {formatMoney(o.total)} ·{" "}
                  {new Date(o.pickup).toLocaleString()}
                </p>
                <Link className="cardLink" href={"/order/" + o.id}>
                  Order details →
                </Link>
                {o.status === "collected" && (
                  <details>
                    <summary>Review pickup</summary>
                    <form onSubmit={(e) => review(e, o.id)}>
                      <label>
                        Rating
                        <select name="rating">
                          {[5, 4, 3, 2, 1].map((n) => (
                            <option key={n}>{n}</option>
                          ))}
                        </select>
                      </label>
                      <label>
                        Review
                        <input name="body" maxLength={1000} required />
                      </label>
                      <button>Submit review</button>
                    </form>
                  </details>
                )}
              </section>
            ))}
            <section className="panel">
              <h3>Saved bakeries</h3>
              {favorites.map((id) => (
                <p key={id}>
                  {id} <button onClick={() => remove(id)}>Remove</button>
                </p>
              ))}
              <Link href="/marketplace">Explore bakeries</Link>
            </section>
            <section className="panel">
              <h3>Account data</h3>
              <button onClick={exportAccount}>Export account</button>{" "}
              <button onClick={deleteAccount}>Delete account</button>
            </section>
          </>
        )}
        {error && <p role="status">{error}</p>}
      </main>
    </>
  );
}
