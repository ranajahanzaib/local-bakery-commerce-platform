"use client";
import { Button } from "@/components/ui/button";
import { useEffect, useState } from "react";
import { DropFields, dropFieldsFromForm } from "./drop-fields";
import { RecipeFields, recipeFromForm } from "./recipe-fields";
type Bakery = {
  id: string;
  name: string;
  products: { id: string; name: string }[];
};
export default function Manage() {
  const [bakeries, setBakeries] = useState<Bakery[]>([]);
  const [bakery, setBakery] = useState("");
  const [notice, setNotice] = useState("");
  const [assessmentProduct, setAssessmentProduct] = useState("");
  function refresh() {
    fetch("/api/v1/workspace")
      .then((r) => r.json())
      .then((data) => {
        if (Array.isArray(data)) {
          setBakeries(data);
          setBakery((old) => old || data[0]?.id || "");
        }
      });
  }
  useEffect(refresh, []);
  async function submit(e: React.FormEvent<HTMLFormElement>, kind: string) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    let body: Record<string, unknown> = {};
    if (kind === "bakeries")
      body = {
        name: f.get("name"),
        slug: f.get("slug"),
        city: f.get("city"),
        zip: f.get("zip"),
        description: f.get("description"),
        timezone: "America/Chicago",
        training: f.get("training") === "on",
      };
    if (kind === "products")
      body = {
        bakeryID: bakery,
        name: f.get("name"),
        description: f.get("description"),
        price: Math.round(Number(f.get("price")) * 100),
        capacity: Number(f.get("capacity")),
        yield: Number(f.get("yield")),
        recipe: recipeFromForm(f),
        reviewed: f.get("reviewed") === "on",
      };
    if (kind === "bake-drops" || kind === "schedules")
      body = {
        bakeryID: bakery,
        ...dropFieldsFromForm(f),
        name: f.get("name"),
        bakeAt: new Date(String(f.get("bake"))).toISOString(),
        opens: new Date(String(f.get("opens"))).toISOString(),
        cutoff: new Date(String(f.get("cutoff"))).toISOString(),
        capacity: Number(f.get("capacity")),
        productLimit: Number(f.get("capacity")),
        pickupCapacity: Number(f.get("capacity")),
        weeks: Number(f.get("weeks") || 1),
      };
    const r = await fetch(
      "/api/v1/" +
        (kind === "bake-drops" && Number(f.get("weeks")) > 1
          ? "schedules"
          : kind),
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      },
    );
    const data = await r.json();
    setNotice(
      r.ok
        ? "Created successfully. Refresh overview to see new drops."
        : data.error,
    );
    if (r.ok) {
      e.currentTarget?.reset();
      refresh();
    }
  }
  async function invite(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const r = await fetch("/api/v1/bakeries/" + bakery + "/staff", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        email: f.get("email"),
        password: f.get("password"),
      }),
    });
    setNotice(r.ok ? "Staff account assigned." : (await r.json()).error);
  }
  async function upload(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const file = f.get("photo");
    if (!(file instanceof File)) return;
    const r = await fetch("/api/v1/products/" + f.get("product") + "/image", {
      method: "POST",
      body: file,
    });
    setNotice(r.ok ? "Product image uploaded." : (await r.json()).error);
  }
  async function connect() {
    const r = await fetch("/api/v1/bakeries/" + bakery + "/stripe", {
      method: "POST",
    });
    const data = await r.json();
    if (r.ok) location.href = data.url;
    else setNotice(data.error);
  }
  async function assess(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const product = String(f.get("product"));
    const r = await fetch("/api/v1/compliance/" + product, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        jurisdiction: "US-TX",
        category: "bakery",
        temperatureControl: f.get("temperature"),
        training: f.has("training"),
        disclosures: f.has("disclosures"),
        allergensReviewed: f.has("allergens"),
        excludedFoodsAbsent: f.has("exclusions"),
        registrationId: f.get("registration"),
        netWeightGrams: Number(f.get("weight")),
        annualIncomeCents: Math.round(Number(f.get("income")) * 100),
      }),
    });
    const result = await r.json();
    setNotice(
      r.ok
        ? "Assessment: " +
            result.status +
            " · " +
            result.findings.map((x: { message: string }) => x.message).join(" ")
        : result.error,
    );
  }
  return (
    <section className="panel">
      <h3>Manage your bakery</h3>
      <details>
        <summary>Set up a bakery</summary>
        <form onSubmit={(e) => submit(e, "bakeries")}>
          {["name", "slug", "city", "zip", "description"].map((n) => (
            <label key={n}>
              {n}
              <input name={n} required />
            </label>
          ))}
          <label>
            <input type="checkbox" name="training" required /> Food safety
            training completed
          </label>
          <button>Create bakery</button>
        </form>
      </details>
      <label>
        Bakery
        <select value={bakery} onChange={(e) => setBakery(e.target.value)}>
          {bakeries.map((b) => (
            <option key={b.id} value={b.id}>
              {b.name}
            </option>
          ))}
        </select>
      </label>
      {bakery && (
        <>
          <details>
            <summary>Assign bakery staff</summary>
            <form onSubmit={invite}>
              <label>
                Email
                <input name="email" type="email" required />
              </label>
              <label>
                Initial password for new staff
                <input
                  name="password"
                  type="password"
                  minLength={12}
                  required
                />
              </label>
              <button>Assign staff</button>
            </form>
          </details>
          <details>
            <summary>Upload product photo</summary>
            <form onSubmit={upload}>
              <label>
                Product
                <select name="product" required>
                  {bakeries
                    .find((b) => b.id === bakery)
                    ?.products.map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.name}
                      </option>
                    ))}
                </select>
              </label>
              <label>
                PNG or JPEG
                <input
                  name="photo"
                  type="file"
                  accept="image/png,image/jpeg"
                  required
                />
              </label>
              <button>Upload to object storage</button>
            </form>
          </details>
          <button type="button" onClick={connect}>
            Set up Stripe Connect
          </button>
          <details>
            <summary>Assess product and print draft label</summary>
            <form onSubmit={assess}>
              <label>
                Product
                <select
                  name="product"
                  required
                  value={assessmentProduct}
                  onChange={(e) => setAssessmentProduct(e.target.value)}
                >
                  <option value="">Select a product</option>
                  {bakeries
                    .find((b) => b.id === bakery)
                    ?.products.map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.name}
                      </option>
                    ))}
                </select>
              </label>
              <label>
                Temperature control
                <select name="temperature" required>
                  <option value="unknown">Unknown</option>
                  <option value="not_required">
                    Not required after review
                  </option>
                  <option value="required">Required</option>
                </select>
              </label>
              <label>
                DSHS registration identifier
                <input name="registration" required />
              </label>
              <label>
                Net weight in grams
                <input name="weight" type="number" min="1" required />
              </label>
              <label>
                Annual gross cottage food income including other sales ($)
                <input
                  name="income"
                  type="number"
                  min="0"
                  step=".01"
                  required
                />
              </label>
              {[
                ["training", "Accredited training completed"],
                ["disclosures", "Required disclosures reviewed"],
                ["allergens", "Allergen information reviewed"],
                ["exclusions", "Excluded foods reviewed and absent"],
              ].map(([n, l]) => (
                <label key={n}>
                  <input name={n} type="checkbox" /> {l}
                </label>
              ))}
              <Button>Evaluate</Button>{" "}
              {assessmentProduct && (
                <a
                  className="cardLink"
                  href={"/api/v1/labels/" + assessmentProduct + "/draft.pdf"}
                >
                  Download draft PDF
                </a>
              )}{" "}
              {assessmentProduct && (
                <a
                  className="cardLink"
                  href={"/api/v1/labels/" + assessmentProduct + "/print.pdf"}
                >
                  Print assessed label
                </a>
              )}
              <p>
                Assessment uses your evidence and does not establish government
                approval.
              </p>
            </form>
          </details>
          <details>
            <summary>Add product</summary>
            <form onSubmit={(e) => submit(e, "products")}>
              {["name", "description", "price"].map((n) => (
                <label key={n}>
                  {n}
                  <input
                    name={n}
                    required
                    type={n === "price" ? "number" : "text"}
                    min={n === "price" ? 0 : undefined}
                    step={n === "price" ? ".01" : undefined}
                  />
                </label>
              ))}
              <RecipeFields />
              <label>
                <input name="reviewed" type="checkbox" required /> I reviewed
                ingredient and allergen information
              </label>
              <button>Save product</button>
            </form>
          </details>
          <details>
            <summary>Publish a bake drop</summary>
            <form onSubmit={(e) => submit(e, "bake-drops")}>
              <label>
                Drop name
                <input name="name" required />
              </label>
              {[
                ["bake", "Bake time"],
                ["opens", "Orders open"],
                ["cutoff", "Order cutoff"],
              ].map(([n, l]) => (
                <label key={n}>
                  {l}
                  <input name={n} type="datetime-local" required />
                </label>
              ))}
              <DropFields
                products={bakeries.find((b) => b.id === bakery)?.products || []}
              />
              <label>
                Capacity
                <input name="capacity" type="number" min="1" required />
              </label>
              <label>
                Weekly drops to generate
                <input
                  name="weeks"
                  type="number"
                  min="1"
                  max="12"
                  defaultValue="1"
                  required
                />
              </label>
              <button>Publish drop schedule</button>
            </form>
          </details>
        </>
      )}
      {notice && <p role="status">{notice}</p>}
    </section>
  );
}
