"use client";
import { useState } from "react";
const allergens = [
  "milk",
  "eggs",
  "fish",
  "crustacean shellfish",
  "tree nuts",
  "peanuts",
  "wheat",
  "soybeans",
  "sesame",
];
export function RecipeFields() {
  const [rows, setRows] = useState([0]);
  return (
    <fieldset>
      <legend>Recipe ingredients per batch</legend>
      {rows.map((key, i) => (
        <fieldset key={key} className="option">
          <legend>Ingredient {i + 1}</legend>
          <label>
            Name
            <input name="ingredient" required />
          </label>
          <label>
            Amount
            <input name="amount" type="number" min=".001" step="any" required />
          </label>
          <label>
            Unit
            <select name="unit">
              {["g", "kg", "ml", "L", "each"].map((u) => (
                <option key={u}>{u}</option>
              ))}
            </select>
          </label>
          <label>
            Declared allergens
            <select name={"allergens-" + key} multiple>
              {allergens.map((a) => (
                <option key={a}>{a}</option>
              ))}
            </select>
          </label>
          <label>
            Cross-contact notes
            <input name="crossContact" />
          </label>
          <label>
            <input type="checkbox" name={"reviewed-" + key} required /> Supplier
            and subingredient information reviewed
          </label>
          <input type="hidden" name="rowKey" value={key} />
          {rows.length > 1 && (
            <button
              type="button"
              onClick={() => setRows(rows.filter((r) => r !== key))}
            >
              Remove ingredient
            </button>
          )}
        </fieldset>
      ))}
      <button
        type="button"
        onClick={() => setRows([...rows, Math.max(...rows) + 1])}
      >
        Add ingredient
      </button>
      <label>
        Units per batch
        <input name="yield" type="number" min="1" defaultValue="1" required />
      </label>
      <label>
        Capacity units per item
        <input
          name="capacity"
          type="number"
          min="1"
          defaultValue="1"
          required
        />
      </label>
    </fieldset>
  );
}
export function recipeFromForm(f: FormData) {
  return f.getAll("rowKey").map((key, i) => ({
    name: String(f.getAll("ingredient")[i]),
    amount: Number(f.getAll("amount")[i]),
    unit: String(f.getAll("unit")[i]),
    allergens: f.getAll("allergens-" + key).map(String),
    reviewed: f.has("reviewed-" + key),
    crossContact: String(f.getAll("crossContact")[i] || ""),
  }));
}
