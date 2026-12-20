import type { components } from "@/lib/api-types";
import {
  ArrowRight,
  ArrowUpRight,
  CalendarDays,
  Clock,
  MapPin,
  Store,
  Wheat,
} from "lucide-react";
import Link from "next/link";
import AnimatedHero from "./animated-hero";
export const dynamic = "force-dynamic";
type Bakery = components["schemas"]["Bakery"];
export default async function Home() {
  let bakeries: Bakery[] = [];
  let offline = false;
  try {
    const r = await fetch(
      `${process.env.API_URL || "http://localhost:8080"}/api/v1/bakeries`,
      { cache: "no-store" },
    );
    if (!r.ok) throw Error();
    bakeries = await r.json();
  } catch {
    offline = true;
  }
  const featured = bakeries[0];
  return (
    <>
      <header>
        <Link className="brand" href="/">
          <span className="mark">
            <Wheat size={25} />
          </span>
          PorchLoaf<span className="branddot">.</span>
        </Link>
        <nav>
          <Link className="active" href="/marketplace">
            Discover
          </Link>
          <Link href="/account">Account</Link>
          <Link href="/dashboard">
            Baker workspace <ArrowUpRight size={15} />
          </Link>
        </nav>
      </header>
      <main className="home">
        <section className="hero">
          <AnimatedHero>
            <div className="eyebrow">
              <span className="line" /> THE NEIGHBORHOOD BAKERY MARKET
            </div>
            <h1>
              Good bread.
              <br />
              <em>Closer to home.</em>
            </h1>
            <p>
              Discover small-batch bakes from local bakers. Reserve your
              favorites ahead of time and pick them up fresh.
            </p>
            <a className="primary" href="#bakeries">
              Explore local bakes <ArrowRight size={18} />
            </a>
          </AnimatedHero>
          <div
            className="heroPhoto"
            role="img"
            aria-label="Artisan bread at a bakery"
          >
            <div className="photoTag">
              <Wheat size={16} /> Fresh from the oven
            </div>
          </div>
        </section>
        <section id="bakeries" className="listing">
          <div className="sectionTop">
            <div>
              <div className="eyebrow">EXPLORE THE MARKET</div>
              <h2>Upcoming bakery drops</h2>
            </div>
            <span className="count">
              <Store size={15} /> {bakeries.length} bakeries
            </span>
          </div>
          {offline && (
            <p role="alert">
              The bakery service is unavailable. Please try again shortly.
            </p>
          )}
          <div className="grid gap-5">
            {bakeries.map((b, i) => (
              <article className="card" key={b.id}>
                <div
                  className="cardImage"
                  style={{
                    backgroundImage: `url(/${b.id.startsWith("bakery-") && ["bakery-1", "bakery-2", "bakery-3"].includes(b.id) ? "bake-" + b.id.split("-").pop() + ".jpg" : "bakery.jpg"})`,
                  }}
                >
                  <span className="pill">
                    <span /> {b.available > 0 ? "Preorders open" : "Sold out"}
                  </span>
                </div>
                <div className="cardBody">
                  <div className="location">
                    <MapPin size={14} /> {b.city}, Texas
                  </div>
                  <h3>{b.name}</h3>
                  <p>{b.description}</p>
                  <div className="details">
                    <span>
                      <CalendarDays size={15} />{" "}
                      {new Date(b.bakeAt).toLocaleDateString("en-US", {
                        weekday: "short",
                        month: "short",
                        day: "numeric",
                        timeZone: "America/Chicago",
                      })}
                    </span>
                    <span>
                      <Clock size={15} /> {b.available} units left
                    </span>
                  </div>
                  <Link
                    className="cardLink"
                    href={`/bakery/${b.slug}?drop=${b.dropId}`}
                  >
                    View bake <ArrowRight size={17} />
                  </Link>
                </div>
              </article>
            ))}
          </div>
        </section>
      </main>
      <footer>
        PorchLoaf · Local development marketplace · Fictional demo listings{" "}
        <span>Texas marketplace</span>
      </footer>
    </>
  );
}
