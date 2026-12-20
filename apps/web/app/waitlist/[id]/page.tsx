"use client";
import Link from "next/link";
import { use, useEffect, useState } from "react";
export default function Waitlist({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const [token, setToken] = useState("");
  const [entry, setEntry] = useState<{
    status: string;
    product: string;
    quantity: number;
  }>();
  const [message, setMessage] = useState("");
  useEffect(() => {
    const t = new URLSearchParams(location.hash.slice(1)).get("token") || "";
    setToken(t);
    fetch("/api/v1/waitlist/" + id, {
      headers: { Authorization: "Bearer " + t },
    })
      .then(async (r) => {
        if (!r.ok) throw Error();
        setEntry(await r.json());
      })
      .catch(() => setMessage("Open the secure link from your email."));
  }, [id]);
  async function withdraw() {
    const r = await fetch("/api/v1/waitlist/" + id + "/withdraw", {
      method: "POST",
      headers: { Authorization: "Bearer " + token },
    });
    if (r.ok && entry) setEntry({ ...entry, status: "withdrawn" });
    else setMessage("Withdrawal failed.");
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
        <h2>Waitlist entry</h2>
        {entry && (
          <section className="panel">
            <h3>{entry.product}</h3>
            <p>
              {entry.quantity} units · {entry.status}
            </p>
            {["waiting", "offered"].includes(entry.status) && (
              <button onClick={withdraw}>Withdraw</button>
            )}
          </section>
        )}
        {message && <p role="status">{message}</p>}
      </main>
    </>
  );
}
