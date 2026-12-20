"use client";
import type { components } from "@/lib/api-types";
import { formatMoney } from "@/lib/money";
import Link from "next/link";
import { use, useEffect, useRef, useState } from "react";
type Product = components["schemas"]["Product"];
type Drop = components["schemas"]["Drop"];
export default function Bakery({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = use(params);
  const [drop, setDrop] = useState<Drop>();
  const [selectedDrop, setSelectedDrop] = useState("");
  const [bakery, setBakery] = useState("");
  const [counts, setCounts] = useState<Record<string, number>>({});
  const [windowId, setWindow] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [waitProduct, setWaitProduct] = useState("");
  const [waitEmail, setWaitEmail] = useState("");
  const [waitQty, setWaitQty] = useState(1);
  const requestKey = useRef("");
  const [demo, setDemo] = useState(true);
  useEffect(() => {
    async function load() {
      try {
        const market = await (await fetch("/api/v1/bakeries")).json();
        const b = market.find((x: { slug: string }) => x.slug === slug);
        if (!b) throw Error();
        setBakery(b.name);
        const requested = new URLSearchParams(location.search).get("drop");
        const id = requested === b.dropId ? requested : b.dropId;
        setSelectedDrop(id);
        const r = await fetch("/api/v1/bake-drops/" + id);
        if (!r.ok) throw Error();
        const d: Drop = await r.json();
        setDrop(d);
        setWindow(d.windows[0]?.id || "");
        setWaitProduct(d.products[0]?.id || "");
        if (d.products[0]) setCounts({ [d.products[0].id]: 1 });
      } catch {
        setMessage("This bakery has no available upcoming bake.");
      }
    }
    load();
    fetch("/api/v1/config")
      .then((r) => r.json())
      .then((c) => setDemo(c.demo));
  }, [slug]);
  function change(id: string, n: number) {
    setCounts((c) => ({ ...c, [id]: n }));
    requestKey.current = "";
  }
  const items = Object.entries(counts)
    .filter(([, n]) => n > 0)
    .map(([productID, quantity]) => ({ productID, quantity }));
  const total =
    drop?.products.reduce((s, p) => s + p.price * (counts[p.id] || 0), 0) || 0;
  async function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setBusy(true);
    const f = new FormData(e.currentTarget);
    requestKey.current ||= crypto.randomUUID();
    try {
      const r = await fetch("/api/v1/reservations", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          dropID: dropId(),
          items,
          windowID: windowId,
          email: f.get("email"),
          customer: f.get("name"),
          key: requestKey.current,
        }),
      });
      const data = await r.json();
      if (!r.ok) throw Error(data.error);
      const pay = await fetch("/api/v1/payments/" + data.id, {
        method: "POST",
        headers: { Authorization: "Bearer " + data.token },
      });
      if (!pay.ok)
        throw Error("Payment unavailable. Reservation expires in 10 minutes.");
      const result = await pay.json();
      if (result.url) {
        sessionStorage.setItem("order-token-" + data.id, data.token);
        location.href = result.url;
        return;
      }
      if (result.token)
        location.href = "/order/" + data.id + "#token=" + result.token;
      else
        setMessage(
          "Order confirmed. Use the secure link in your confirmation email.",
        );
    } catch (e) {
      setMessage(String(e));
    } finally {
      setBusy(false);
    }
  }
  function dropId() {
    return selectedDrop;
  }
  async function join() {
    const r = await fetch("/api/v1/waitlist", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        dropID: dropId(),
        productID: waitProduct,
        quantity: waitQty,
        email: waitEmail,
      }),
    });
    setMessage(r.ok ? "You joined the waitlist." : (await r.json()).error);
  }
  return (
    <>
      <header>
        <Link className="brand" href="/">
          PorchLoaf.
        </Link>
        <Link href="/">Back to market</Link>
      </header>
      <main className="narrow">
        <div className="eyebrow">{bakery || "BAKERY STOREFRONT"}</div>
        <h2>{drop?.name || "Upcoming bake"}</h2>
        {drop && (
          <form onSubmit={submit} className="panel">
            <h3>Reserve your preorder</h3>
            <p>
              Orders close{" "}
              {new Date(drop.cutoff).toLocaleString("en-US", {
                timeZone: "America/Chicago",
              })}{" "}
              Central
            </p>
            {drop.products.map((p) => (
              <div className="option" key={p.id}>
                <div>
                  {p.image && (
                    <img src={p.image} alt={p.name} className="productPhoto" />
                  )}
                  <strong>
                    {p.name} · {formatMoney(p.price)}
                  </strong>
                  <p>{p.description}</p>
                  <small>Ingredients: {p.ingredients}</small>
                  <br />
                  <small>Contains: {p.allergens}</small>
                  {p.netWeightGrams > 0 && (
                    <p>Net weight: {p.netWeightGrams} g</p>
                  )}
                  <small>{p.available} units remaining in product limit</small>
                  <label>
                    Quantity
                    <input
                      type="number"
                      min="0"
                      max="100"
                      value={counts[p.id] || 0}
                      onChange={(e) => change(p.id, Number(e.target.value))}
                    />
                  </label>
                </div>
              </div>
            ))}
            <label>
              Pickup window
              <select
                value={windowId}
                onChange={(e) => {
                  setWindow(e.target.value);
                  requestKey.current = "";
                }}
              >
                {drop.windows.map((w) => (
                  <option key={w.id} value={w.id}>
                    {new Date(w.starts).toLocaleString("en-US", {
                      timeZone: "America/Chicago",
                    })}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Your name
              <input name="name" required />
            </label>
            <label>
              Email
              <input name="email" type="email" required />
            </label>
            <p>
              THIS PRODUCT WAS PRODUCED IN A PRIVATE RESIDENCE THAT IS NOT
              SUBJECT TO GOVERNMENTAL LICENSING OR INSPECTION.
            </p>
            <p>
              Total {formatMoney(total)} ·{" "}
              {demo
                ? "Development payment simulator"
                : "Secure Stripe checkout"}
            </p>
            <button disabled={busy || items.length === 0}>
              {demo ? "Reserve and simulate payment" : "Continue to payment"}
            </button>
          </form>
        )}
        {drop && (
          <section className="panel">
            <h3>Join the waitlist</h3>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                join();
              }}
            >
              <label>
                Product
                <select
                  value={waitProduct}
                  onChange={(e) => setWaitProduct(e.target.value)}
                >
                  {drop.products.map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.name}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                Quantity
                <input
                  type="number"
                  min="1"
                  max="100"
                  value={waitQty}
                  onChange={(e) => setWaitQty(+e.target.value)}
                  required
                />
              </label>
              <label>
                Email
                <input
                  type="email"
                  required
                  value={waitEmail}
                  onChange={(e) => setWaitEmail(e.target.value)}
                />
              </label>
              <button>Join waitlist</button>
            </form>
          </section>
        )}
        {message && <p role="status">{message}</p>}
      </main>
    </>
  );
}
