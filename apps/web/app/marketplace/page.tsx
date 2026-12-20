"use client";
import { centers, distanceMiles } from "@/lib/locations";
import dynamic from "next/dynamic";
import Link from "next/link";
import { useEffect, useState } from "react";
const MarketMap = dynamic(() => import("./map"), { ssr: false });
type Bakery = {
  id: string;
  slug: string;
  name: string;
  city: string;
  zip: string;
  products: string;
  description: string;
  dropId: string;
  bakeAt: string;
  available: number;
};
export default function Marketplace() {
  const [list, setList] = useState<Bakery[]>([]);
  const [query, setQuery] = useState("");
  const [product, setProduct] = useState("");
  const [date, setDate] = useState("");
  const [available, setAvailable] = useState(false);
  const [map, setMap] = useState(false);
  const [coords, setCoords] = useState<[number, number]>();
  const [radius, setRadius] = useState(25);
  const [favorites, setFavorites] = useState<string[]>([]);
  const [saved, setSaved] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    fetch("/api/v1/bakeries")
      .then(async (r) => {
        if (!r.ok) throw Error();
        setList(await r.json());
      })
      .catch(() => setError("Marketplace unavailable."));
    fetch("/api/v1/favorites").then(async (r) => {
      if (r.ok) setFavorites(await r.json());
    });
  }, []);
  function locate() {
    if (!navigator.geolocation) {
      setError("Location is unavailable.");
      return;
    }
    navigator.geolocation.getCurrentPosition(
      (p) => {
        setCoords([p.coords.latitude, p.coords.longitude]);
        setError("");
      },
      () =>
        setError(
          "Location permission was denied. Search by city or ZIP instead.",
        ),
    );
  }
  async function favorite(id: string) {
    const r = await fetch("/api/v1/favorites/" + id, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ remove: favorites.includes(id) }),
    });
    if (!r.ok) {
      setError("Sign in to save bakeries.");
      return;
    }
    setFavorites((old) =>
      old.includes(id) ? old.filter((x) => x !== id) : [...old, id],
    );
  }
  const filtered = list
    .filter((b) => {
      if (
        query &&
        ![b.city, b.zip, b.name]
          .join(" ")
          .toLowerCase()
          .includes(query.toLowerCase())
      )
        return false;
      if (product && !b.products.toLowerCase().includes(product.toLowerCase()))
        return false;
      if (
        date &&
        new Date(b.bakeAt).toLocaleDateString("en-CA", {
          timeZone: "America/Chicago",
        }) !== date
      )
        return false;
      if (
        (available && b.available <= 0) ||
        (saved && !favorites.includes(b.id))
      )
        return false;
      if (
        coords &&
        (!centers[b.city] || distanceMiles(coords, centers[b.city]) > radius)
      )
        return false;
      return true;
    })
    .sort(
      (a, b) =>
        Number(b.available > 0) - Number(a.available > 0) ||
        Date.parse(a.bakeAt) - Date.parse(b.bakeAt),
    );
  return (
    <>
      <header>
        <Link className="brand" href="/">
          PorchLoaf.
        </Link>
        <Link href="/account">Customer account</Link>
      </header>
      <main className="narrow">
        <div className="eyebrow">LOCAL MARKETPLACE</div>
        <h2>Find your next bake</h2>
        <section className="panel">
          <label>
            City, ZIP or bakery
            <input value={query} onChange={(e) => setQuery(e.target.value)} />
          </label>
          <label>
            Product search
            <input
              value={product}
              onChange={(e) => setProduct(e.target.value)}
              placeholder="Sourdough, cookies…"
            />
          </label>
          <label>
            Bake date
            <input
              type="date"
              value={date}
              onChange={(e) => setDate(e.target.value)}
            />
          </label>
          <label>
            <input
              type="checkbox"
              checked={available}
              onChange={(e) => setAvailable(e.target.checked)}
            />{" "}
            Available preorders only
          </label>
          <label>
            <input
              type="checkbox"
              checked={saved}
              onChange={(e) => setSaved(e.target.checked)}
            />{" "}
            Saved bakeries only
          </label>
          <button onClick={locate}>Use my location</button>{" "}
          {coords && (
            <>
              <label>
                Distance (miles)
                <input
                  type="number"
                  min="1"
                  value={radius}
                  onChange={(e) => setRadius(+e.target.value)}
                />
              </label>
              <button onClick={() => setCoords(undefined)}>
                Clear location
              </button>
            </>
          )}
        </section>
        <div className="metrics">
          <button onClick={() => setMap(false)}>List view</button>
          <button onClick={() => setMap(true)}>Map view</button>
        </div>
        <p>{filtered.length} upcoming bakeries</p>
        {error && (
          <p role="status">
            {error} <Link href="/account">Customer account</Link>
          </p>
        )}
        {map ? (
          <>
            <p>Markers show approximate city centers.</p>
            <MarketMap bakeries={filtered} />
          </>
        ) : (
          filtered.map((b) => (
            <article className="panel" key={b.id}>
              <div className="eyebrow">
                {b.city}, Texas {b.zip}
              </div>
              <h3>{b.name}</h3>
              <p>{b.description}</p>
              <p>{b.available} production units available</p>
              <Link
                className="cardLink"
                href={"/bakery/" + b.slug + "?drop=" + b.dropId}
              >
                View bake →
              </Link>
              <button onClick={() => favorite(b.id)}>
                {favorites.includes(b.id) ? "Remove favorite" : "Save bakery"}
              </button>
            </article>
          ))
        )}
      </main>
    </>
  );
}
