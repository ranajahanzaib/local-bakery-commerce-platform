"use client";
import { useState } from "react";
export function DropFields({
  products,
}: {
  products: { id: string; name: string }[];
}) {
  const [windows, setWindows] = useState([0]);
  return (
    <>
      <fieldset>
        <legend>Participating products</legend>
        {products.map((p) => (
          <div className="option" key={p.id}>
            <label>
              <input type="checkbox" name="products" value={p.id} /> {p.name}
            </label>
            <label>
              Product limit
              <input
                name={"limit-" + p.id}
                type="number"
                min="1"
                defaultValue="20"
                required
              />
            </label>
          </div>
        ))}
      </fieldset>
      <fieldset>
        <legend>Pickup windows</legend>
        {windows.map((id, i) => (
          <div className="option" key={id}>
            <div>
              <label>
                Window {i + 1} starts
                <input type="datetime-local" name="windowStart" required />
              </label>
              <label>
                Ends
                <input type="datetime-local" name="windowEnd" required />
              </label>
              <label>
                Pickup capacity
                <input
                  type="number"
                  name="windowCapacity"
                  min="1"
                  defaultValue="20"
                  required
                />
              </label>
              {windows.length > 1 && (
                <button
                  type="button"
                  onClick={() => setWindows(windows.filter((w) => w !== id))}
                >
                  Remove window
                </button>
              )}
            </div>
          </div>
        ))}
        <button
          type="button"
          onClick={() => setWindows([...windows, Math.max(...windows) + 1])}
        >
          Add pickup window
        </button>
      </fieldset>
    </>
  );
}
export function dropFieldsFromForm(f: FormData) {
  return {
    products: f
      .getAll("products")
      .map((id) => ({
        productID: String(id),
        limit: Number(f.get("limit-" + id)),
      })),
    windows: f
      .getAll("windowStart")
      .map((s, i) => ({
        start: new Date(String(s)).toISOString(),
        end: new Date(String(f.getAll("windowEnd")[i])).toISOString(),
        capacity: Number(f.getAll("windowCapacity")[i]),
      })),
  };
}
