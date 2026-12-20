"use client";
import { formatMoney } from "@/lib/money";
import Link from "next/link";
import { useEffect, useState } from "react";
type Bakery = { id: string; name: string };
type Analytics = {
  bakery: string;
  year: number;
  platformRevenue: number;
  externalIncome: number;
  orders: number;
  collected: number;
  customers: number;
  repeatOrders: number;
  waitlist: number;
  cancelled: number;
  days: {
    id: string;
    name: string;
    bakeAt: string;
    capacity: number;
    reserved: number;
    revenue: number;
  }[];
};
export default function AnalyticsPage() {
  const [bakeries, setBakeries] = useState<Bakery[]>([]);
  const [id, setId] = useState("");
  const [data, setData] = useState<Analytics>();
  const [error, setError] = useState("");
  useEffect(() => {
    fetch("/api/v1/workspace")
      .then(async (r) => {
        if (!r.ok) throw Error();
        const b = await r.json();
        setBakeries(b);
        setId(b[0]?.id || "");
      })
      .catch(() => setError("Sign in to view analytics."));
  }, []);
  function load() {
    if (id)
      fetch("/api/v1/analytics/" + id)
        .then(async (r) => {
          if (!r.ok) throw Error();
          setData(await r.json());
        })
        .catch(() => setError("Unable to load analytics."));
  }
  useEffect(load, [id]);
  async function income(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const r = await fetch("/api/v1/analytics/" + id + "/income", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        year: data?.year,
        amount: Math.round(Number(f.get("amount")) * 100),
        note: f.get("note"),
      }),
    });
    if (r.ok) {
      setError("Income recorded.");
      load();
    } else setError((await r.json()).error);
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
        <div className="eyebrow">SALES ANALYTICS</div>
        <h2>Revenue overview</h2>
        <label>
          Bakery
          <select value={id} onChange={(e) => setId(e.target.value)}>
            {bakeries.map((b) => (
              <option key={b.id} value={b.id}>
                {b.name}
              </option>
            ))}
          </select>
        </label>
        {data && (
          <>
            <section className="panel">
              <h3>{data.year} recorded income</h3>
              <div className="metrics">
                <div>
                  Platform sales
                  <strong>{formatMoney(data.platformRevenue)}</strong>
                </div>
                <div>
                  Outside sales
                  <strong>{formatMoney(data.externalIncome)}</strong>
                </div>
                <div>
                  Total recorded
                  <strong>
                    {formatMoney(data.platformRevenue + data.externalIncome)}
                  </strong>
                </div>
              </div>
              <p>
                Confirm all relevant income. Platform sales alone may omit other
                cottage-food sales.
              </p>
              <p>
                {data.orders} confirmed orders · {data.collected} collected ·{" "}
                {data.waitlist} waitlist entries · {data.cancelled}{" "}
                cancellations
              </p>
            </section>
            <section className="panel">
              <h3>Revenue by bake day</h3>
              {data.days.map((d) => (
                <p key={d.id}>
                  <strong>{d.name}</strong> ·{" "}
                  {new Date(d.bakeAt).toLocaleDateString()}
                  <br />
                  {formatMoney(d.revenue)} · {d.reserved}/{d.capacity} capacity
                  units
                </p>
              ))}
            </section>
            <form className="panel" onSubmit={income}>
              <h3>Record outside income</h3>
              <label>
                Amount ($)
                <input
                  type="number"
                  name="amount"
                  min="0.01"
                  step=".01"
                  required
                />
              </label>
              <label>
                Source or note
                <input name="note" required />
              </label>
              <button>Record income</button>
            </form>
          </>
        )}
        {error && <p role="status">{error}</p>}
      </main>
    </>
  );
}
