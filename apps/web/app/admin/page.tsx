"use client";
import Link from "next/link";
import { useEffect, useState } from "react";
type Version = { version: string; status: string; pack: unknown };
export default function Admin() {
  const [bakeries, setBakeries] = useState<
    { id: string; name: string; city: string; suspended: boolean }[]
  >([]);
  const [report, setReport] = useState<Record<string, number>>({});
  const [audit, setAudit] = useState<
    { action: string; resource: string; created: string }[]
  >([]);
  const [active, setActive] = useState<unknown>();
  const [versions, setVersions] = useState<Version[]>([]);
  const [draft, setDraft] = useState("");
  const [message, setMessage] = useState("");
  const [authorized, setAuthorized] = useState(false);
  const [simulation, setSimulation] = useState("");
  const [evidence, setEvidence] = useState(
    '{"jurisdiction":"US-TX","category":"bakery","temperatureControl":"not_required"}',
  );
  async function load() {
    const r = await fetch("/api/v1/admin/rules");
    if (!r.ok) {
      setAuthorized(false);
      return;
    }
    const d = await r.json();
    const [b, m, a] = await Promise.all(
      ["bakeries", "reports", "audit"].map((x) =>
        fetch("/api/v1/admin/" + x).then((r) => r.json()),
      ),
    );
    setBakeries(b);
    setReport(m);
    setAudit(a);
    setAuthorized(true);
    setActive(d.active);
    setVersions(d.versions);
    setDraft((old) => old || JSON.stringify(d.active, null, 2));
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
      setMessage("Invalid credentials");
      return;
    }
    await load();
  }
  async function save(simulate = false) {
    try {
      const pack = JSON.parse(draft);
      const body = simulate
        ? {
            pack,
            evidence: JSON.parse(evidence),
            date: new Date().toISOString().slice(0, 10),
          }
        : pack;
      const r = await fetch(
        "/api/v1/admin/rules" + (simulate ? "/simulate" : ""),
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(body),
        },
      );
      const d = await r.json();
      if (simulate) setSimulation(JSON.stringify(d, null, 2));
      else {
        setMessage(r.ok ? "Draft saved." : d.error);
        if (r.ok) load();
      }
    } catch {
      setMessage("Enter valid JSON.");
    }
  }
  async function moderate(id: string, suspended: boolean) {
    const reason = prompt("Enter the moderation reason");
    if (!reason) return;
    const r = await fetch("/api/v1/admin/bakeries/" + id, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ suspended, reason }),
    });
    setMessage(r.ok ? "Moderation saved." : (await r.json()).error);
    if (r.ok) load();
  }
  async function publish(version: string) {
    if (
      !confirm(
        "Publish this version after reviewing its sources and effective date?",
      )
    )
      return;
    const r = await fetch(
      "/api/v1/admin/rules/" + encodeURIComponent(version) + "/publish",
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ sourcesReviewed: true }),
      },
    );
    setMessage(r.ok ? "Published." : (await r.json()).error);
    if (r.ok) load();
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
        <div className="eyebrow">PLATFORM ADMINISTRATION</div>
        <h2>Rule management</h2>
        {!authorized ? (
          <form className="panel" onSubmit={login}>
            <h3>Administrator sign in</h3>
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
          <>
            <section className="panel">
              <h3>Platform reports</h3>
              {Object.entries(report).map(([k, v]) => (
                <p key={k}>
                  {k}: {v}
                </p>
              ))}
            </section>
            <section className="panel">
              <h3>Bakery moderation</h3>
              {bakeries.map((b) => (
                <p key={b.id}>
                  {b.name} · {b.city}{" "}
                  <button onClick={() => moderate(b.id, !b.suspended)}>
                    {b.suspended ? "Restore" : "Suspend"}
                  </button>
                </p>
              ))}
            </section>
            <section className="panel">
              <h3>Audit log</h3>
              {audit.map((a, i) => (
                <p key={i}>
                  {a.action} · {a.resource} ·{" "}
                  {new Date(a.created).toLocaleString()}
                </p>
              ))}
            </section>
            <section className="panel">
              <h3>Rule pack editor</h3>
              <p>
                Use a new version identifier and review source citations before
                publication.
              </p>
              <label>
                Pack JSON
                <textarea
                  rows={20}
                  value={draft}
                  onChange={(e) => setDraft(e.target.value)}
                />
              </label>
              <button onClick={() => save()}>Save draft</button>
            </section>
            <section className="panel">
              <h3>Versions</h3>
              {versions.map((v) => (
                <p key={v.version}>
                  {v.version} · {v.status}{" "}
                  {v.status === "draft" && (
                    <>
                      <button
                        onClick={() =>
                          setDraft(JSON.stringify(v.pack, null, 2))
                        }
                      >
                        Inspect
                      </button>{" "}
                      <button onClick={() => publish(v.version)}>
                        Publish reviewed version
                      </button>
                    </>
                  )}
                </p>
              ))}
            </section>
            <section className="panel">
              <h3>Rule simulation</h3>
              <label>
                Evidence JSON
                <textarea
                  rows={7}
                  value={evidence}
                  onChange={(e) => setEvidence(e.target.value)}
                />
              </label>
              <button onClick={() => save(true)}>Simulate editor pack</button>
              <pre>{simulation}</pre>
            </section>
          </>
        )}
        {message && <p role="status">{message}</p>}
      </main>
    </>
  );
}
