// Approximate city centers used only for public discovery.
export const centers: Record<string, [number, number]> = {
  Austin: [30.267, -97.743],
  Dallas: [32.777, -96.797],
  Houston: [29.76, -95.37],
  Fredericksburg: [30.276, -98.872],
};
export function distanceMiles(a: [number, number], b: [number, number]) {
  const rad = (n: number) => (n * Math.PI) / 180;
  const dLat = rad(b[0] - a[0]),
    dLon = rad(b[1] - a[1]);
  const h =
    Math.sin(dLat / 2) ** 2 +
    Math.cos(rad(a[0])) * Math.cos(rad(b[0])) * Math.sin(dLon / 2) ** 2;
  return 3959 * 2 * Math.asin(Math.min(1, Math.sqrt(h)));
}
