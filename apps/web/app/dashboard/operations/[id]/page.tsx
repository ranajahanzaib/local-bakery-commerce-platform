"use client";
import Link from "next/link";
import { use, useEffect, useState } from "react";
type Line = {
  name: string;
  quantity: number;
  ingredients: string;
  allergens: string;
};
type Pickup = {
  id: string;
  customer: string;
  quantity: number;
  status: string;
  fulfillment: string;
  starts: string;
};
export default function Operations({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const [search, setSearch] = useState("");
  const [plan, setPlan] = useState<{
    batches: { product: string; quantity: number; batches: number }[];
    ingredients: { name: string; amount: number; unit: string }[];
    warnings: string[];
  }>();
  const [lines, setLines] = useState<Line[]>([]);
  const [orders, setOrders] = useState<Pickup[]>([]);
  const [error, setError] = useState("");
  function load() {
    Promise.all(
      ["production", "pickups"].map((x) => fetch("/api/v1/" + x + "/" + id)),
    )
      .then(async ([a, b]) => {
        if (!a.ok || !b.ok) throw Error();
        setLines(await a.json());
        setOrders(await b.json());
      })
      .catch(() =>
        setError("Sign in to your bakery workspace to view operations."),
      );
  }
  useEffect(() => {
    load();
    fetch("/api/v1/production-plan/" + id)
      .then((r) => r.json())
      .then(setPlan);
  }, [id]);
  async function collect(o: Pickup) {
    const r = await fetch("/api/v1/pickups/" + o.id, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ undo: o.status === "collected" }),
    });
    if (r.ok) load();
    else setError("Unable to update pickup.");
  }
  async function transition(id: string, state: string) {
    const r = await fetch("/api/v1/pickups/" + id, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ state }),
    });
    if (r.ok) load();
    else setError((await r.json()).error);
  }
  function csv() {
    if (!plan) return;
    const quote = (s: string | number) =>
      '"' + String(s).replaceAll('"', '""') + '"';
    const rows = [
      ["Ingredient", "Amount", "Unit"],
      ...plan.ingredients.map((i) => [i.name, i.amount, i.unit]),
    ];
    const blob = new Blob(
      [rows.map((r) => r.map(quote).join(",")).join("\n")],
      { type: "text/csv" },
    );
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = "production.csv";
    a.click();
    URL.revokeObjectURL(url);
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
        <div className="eyebrow">BAKE OPERATIONS</div>
        <h2>Production & pickups</h2>
        <section className="panel">
          <h3>Production sheet</h3>
          {plan && (
            <>
              <h4>Recipe batches after cutoff</h4>
              {plan.batches.map((b, i) => (
                <p key={i}>
                  {b.product} · {b.quantity} units · {b.batches} batches
                </p>
              ))}
              <h4>Ingredient requirements</h4>
              {plan.ingredients.map((v, i) => (
                <p key={i}>
                  {v.name} · {v.amount} {v.unit}
                </p>
              ))}
              {plan.warnings.map((w, i) => (
                <p role="alert" key={i}>
                  {w}
                </p>
              ))}
            </>
          )}
          {lines.map((l, i) => (
            <p key={i}>
              <strong>
                {l.quantity} × {l.name}
              </strong>
              <br />
              Ingredients: {l.ingredients}
              <br />
              Contains: {l.allergens}
            </p>
          ))}
          <button onClick={() => window.print()}>Print sheet</button>{" "}
          <button onClick={csv}>Export CSV</button>
        </section>
        <section className="panel">
          <h3>Pickup manifest</h3>
          <label>
            Search customer or pickup code
            <input value={search} onChange={(e) => setSearch(e.target.value)} />
          </label>
          {orders
            .filter((o) =>
              (o.customer + " " + o.id)
                .toLowerCase()
                .includes(search.toLowerCase()),
            )
            .map((o) => (
              <div className="option" key={o.id}>
                <div>
                  <strong>
                    {o.customer} · {o.quantity} units
                  </strong>
                  <small>Pickup code {o.id}</small>
                  <p>
                    {new Date(o.starts).toLocaleString()} · {o.status} ·{" "}
                    {o.fulfillment}
                  </p>
                  {o.status !== "collected" && o.fulfillment === "pending" && (
                    <button onClick={() => transition(o.id, "preparing")}>
                      Start preparing
                    </button>
                  )}
                  {o.fulfillment === "preparing" && (
                    <button onClick={() => transition(o.id, "ready")}>
                      Mark ready
                    </button>
                  )}
                  {o.fulfillment === "ready" && (
                    <button onClick={() => transition(o.id, "no_show")}>
                      Mark no-show
                    </button>
                  )}
                  {o.fulfillment === "no_show" && (
                    <button
                      onClick={() => transition(o.id, "ready_from_no_show")}
                    >
                      Restore ready
                    </button>
                  )}
                  {(o.fulfillment === "ready" || o.status === "collected") && (
                    <button onClick={() => collect(o)}>
                      {o.status === "collected"
                        ? "Undo collection"
                        : "Mark collected"}
                    </button>
                  )}
                </div>
              </div>
            ))}
        </section>
        {error && <p role="alert">{error}</p>}
      </main>
    </>
  );
}
