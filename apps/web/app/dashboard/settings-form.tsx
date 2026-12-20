"use client";
import { useState } from "react";
export default function SettingsForm({
  id,
  initial,
}: {
  id: string;
  initial: Record<string, unknown>;
}) {
  const [message, setMessage] = useState("");
  async function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const r = await fetch("/api/v1/bakeries/" + id, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        name: f.get("name"),
        description: f.get("description"),
        city: f.get("city"),
        zip: f.get("public_zip"),
        timezone: f.get("timezone"),
        training: f.has("training"),
      }),
    });
    setMessage(r.ok ? "Settings saved." : (await r.json()).error);
  }
  return (
    <form onSubmit={submit}>
      {["name", "description", "city", "public_zip", "timezone"].map((k) => (
        <label key={k}>
          {k.replace("_", " ")}
          <input name={k} defaultValue={String(initial[k] || "")} required />
        </label>
      ))}
      <label>
        <input
          type="checkbox"
          name="training"
          defaultChecked={Boolean(initial.training)}
        />{" "}
        Training completed
      </label>
      <button>Save settings</button>
      {message && <p role="status">{message}</p>}
    </form>
  );
}
