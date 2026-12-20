"use client";
import { centers } from "@/lib/locations";
import "leaflet/dist/leaflet.css";
import Link from "next/link";
import { CircleMarker, MapContainer, Popup, TileLayer } from "react-leaflet";
export default function MarketMap({
  bakeries,
}: {
  bakeries: {
    id: string;
    name: string;
    city: string;
    slug: string;
    dropId: string;
  }[];
}) {
  return (
    <MapContainer
      center={[31, -98]}
      zoom={6}
      style={{ height: 420, width: "100%", borderRadius: 12 }}
    >
      <TileLayer
        url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
        attribution="&copy; OpenStreetMap contributors"
      />
      {bakeries.map(
        (b) =>
          centers[b.city] && (
            <CircleMarker
              key={b.id}
              center={centers[b.city]}
              radius={10}
              pathOptions={{
                color: "#9c5426",
                fillColor: "#d58a4c",
                fillOpacity: 0.85,
              }}
            >
              <Popup>
                <Link href={"/bakery/" + b.slug + "?drop=" + b.dropId}>
                  {b.name}
                </Link>
                <br />
                Approximate city location
              </Popup>
            </CircleMarker>
          ),
      )}
    </MapContainer>
  );
}
