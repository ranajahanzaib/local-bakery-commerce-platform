"use client";
import Link from "next/link";
import { use, useEffect, useState } from "react";
import SettingsForm from "../settings-form";
const sections = [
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
];
type Bakery = { id: string; name: string };
export default function Section({
  params,
}: {
  params: Promise<{ section: string }>;
}) {
  const { section } = use(params);
  const [bakeries, setBakeries] = useState<Bakery[]>([]);
  const [id, setId] = useState("");
  const [rows, setRows] = useState<Record<string, unknown>[]>([]);
  const [error, setError] = useState("");
  useEffect(() => {
    fetch("/api/v1/workspace")
      .then(async (r) => {
        if (!r.ok) throw Error();
        const b = await r.json();
        setBakeries(b);
        setId(b[0]?.id || "");
      })
      .catch(() => setError("Sign in to access your workspace."));
  }, []);
  useEffect(() => {
    if (id)
      fetch("/api/v1/workspace/" + id + "/" + section)
        .then(async (r) => {
          if (!r.ok) throw Error();
          setRows(await r.json());
        })
        .catch(() => setError("Section unavailable."));
  }, [id, section]);
  return (
    <>
      <header>
        <Link className="brand" href="/">
          PorchLoaf.
        </Link>
        <Link href="/dashboard">Baker workspace</Link>
      </header>
      <main className="narrow">
        <div className="eyebrow">BAKER WORKSPACE</div>
        <h2>{section.charAt(0).toUpperCase() + section.slice(1)}</h2>
        <nav className="metrics">
          {sections.map((s) => (
            <Link className="cardLink" key={s} href={"/dashboard/" + s}>
              {s}
            </Link>
          ))}
        </nav>
        <section className="panel">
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
          <Link className="cardLink" href="/dashboard">
            Manage products, schedules and settings →
          </Link>
          {section === "settings" && rows[0] && (
            <SettingsForm key={id} id={id} initial={rows[0]} />
          )}
          {rows.map((r, i) => (
            <article className="option" key={i}>
              <div>
                {Object.entries(r)
                  .filter(([k]) => k !== "id")
                  .map(([k, v]) => (
                    <p key={k}>
                      <strong>{k.replaceAll("_", " ")}</strong> ·{" "}
                      {typeof v === "object" ? JSON.stringify(v) : String(v)}
                    </p>
                  ))}
                {section === "labels" && (
                  <a
                    className="cardLink"
                    href={"/api/v1/labels/" + r.id + "/print.pdf"}
                  >
                    Print assessed label
                  </a>
                )}
                {["production", "pickups", "drops", "calendar"].includes(
                  section,
                ) && (
                  <Link
                    className="cardLink"
                    href={"/dashboard/operations/" + r.id}
                  >
                    Open operations →
                  </Link>
                )}
              </div>
            </article>
          ))}
          {id && rows.length === 0 && <p>No records yet.</p>}
        </section>
        {error && (
          <p role="alert">
            {error} <Link href="/dashboard">Sign in</Link>
          </p>
        )}
      </main>
    </>
  );
}
