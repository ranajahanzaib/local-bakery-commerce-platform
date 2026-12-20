"use client";
import { formatMoney } from "@/lib/money";
import Link from "next/link";
import { use, useEffect, useState } from "react";
type Order = {
  customer: string;
  status: string;
  bakery: string;
  total: number;
  quantity: number;
  pickup: string;
  canCancel: boolean;
};
export default function OrderPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const [token, setToken] = useState("");
  const [order, setOrder] = useState<Order>();
  const [error, setError] = useState("");
  const [demo, setDemo] = useState(true);
  function load(t: string) {
    fetch("/api/v1/orders/" + id, { headers: { Authorization: "Bearer " + t } })
      .then(async (r) => {
        if (!r.ok) throw Error();
        setOrder(await r.json());
      })
      .catch(() => setError("Order access expired or unavailable."));
  }
  useEffect(() => {
    const t =
      new URLSearchParams(location.hash.slice(1)).get("token") ||
      sessionStorage.getItem("order-token-" + id) ||
      "";
    setToken(t);
    load(t);
    fetch("/api/v1/config")
      .then((r) => r.json())
      .then((c) => setDemo(c.demo));
  }, [id]);
  async function action(kind: "cancel" | "pay") {
    const r = await fetch(
      kind === "cancel"
        ? "/api/v1/orders/" + id + "/cancel"
        : "/api/v1/payments/" + id,
      { method: "POST", headers: { Authorization: "Bearer " + token } },
    );
    if (r.ok) {
      if (kind === "pay") {
        const p = await r.json();
        if (p.url) {
          sessionStorage.setItem("order-token-" + id, token);
          location.href = p.url;
          return;
        }
        if (p.token) {
          location.hash = "token=" + p.token;
          setToken(p.token);
          load(p.token);
          return;
        }
      }
      load(token);
    } else setError((await r.json()).error);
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
        <div className="eyebrow">CUSTOMER ORDER</div>
        <h2>Pickup details</h2>
        {order && (
          <section className="panel">
            <h3>{order.bakery}</h3>
            <p>
              {order.customer} · {order.status}
            </p>
            <p>
              {order.quantity} units · {formatMoney(order.total)}
            </p>
            <p>Pickup {new Date(order.pickup).toLocaleString()}</p>
            {order.status === "reserved" && !demo && (
              <p>Payment may be processing. Refresh to check confirmation.</p>
            )}
            {order.status === "reserved" && (
              <button onClick={() => action("pay")}>
                Accept offer and continue to payment
              </button>
            )}
            {order.canCancel && (
              <button onClick={() => action("cancel")}>Cancel order</button>
            )}
            <p>Reference {id}</p>
            <button onClick={() => window.print()}>Print receipt</button>
          </section>
        )}
        {error && <p role="alert">{error}</p>}
      </main>
    </>
  );
}
