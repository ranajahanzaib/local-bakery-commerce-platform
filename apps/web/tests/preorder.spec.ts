import { expect, test } from "@playwright/test";
test("baker publishes and fulfills a reviewed preorder", async ({
  request,
}, info) => {
  test.skip(info.project.name !== "desktop", "Run the stateful workflow once");
  const suffix = Date.now().toString(36);
  const login = await request.post("/api/v1/login", {
    data: { email: "baker@porchloaf.test", password: "porchloaf-demo" },
  });
  expect(login.ok()).toBeTruthy();
  const bakery = await request.post("/api/v1/bakeries", {
    data: {
      name: "Test " + suffix,
      slug: "test-" + suffix,
      city: "Austin",
      zip: "78701",
      description: "Test bakery",
      timezone: "America/Chicago",
      training: true,
    },
  });
  expect(bakery.ok()).toBeTruthy();
  const bakeryID = (await bakery.json()).id;
  const product = await request.post("/api/v1/products", {
    data: {
      bakeryID,
      name: "Country loaf",
      description: "Test loaf",
      price: 1200,
      capacity: 1,
      yield: 4,
      reviewed: true,
      recipe: [
        {
          name: "Flour",
          amount: 500,
          unit: "g",
          allergens: ["wheat"],
          reviewed: true,
        },
        {
          name: "Water",
          amount: 350,
          unit: "g",
          allergens: [],
          reviewed: true,
        },
      ],
    },
  });
  expect(product.ok()).toBeTruthy();
  const productID = (await product.json()).id;
  const assessment = await request.post("/api/v1/compliance/" + productID, {
    data: {
      jurisdiction: "US-TX",
      category: "bakery",
      temperatureControl: "not_required",
      training: true,
      disclosures: true,
      allergensReviewed: true,
      excludedFoodsAbsent: true,
      registrationId: "TEST-123",
      netWeightGrams: 750,
      annualIncomeCents: 0,
    },
  });
  expect((await assessment.json()).status).toBe("requirements_met");
  const now = Date.now();
  const iso = (hours: number) => new Date(now + hours * 3600000).toISOString();
  const drop = await request.post("/api/v1/bake-drops", {
    data: {
      bakeryID,
      name: "Saturday bake",
      bakeAt: iso(48),
      opens: iso(-1),
      cutoff: iso(24),
      capacity: 20,
      products: [{ productID, limit: 20 }],
      windows: [{ start: iso(50), end: iso(51), capacity: 20 }],
    },
  });
  expect(drop.ok()).toBeTruthy();
  const dropID = (await drop.json()).id;
  const details = await (
    await request.get("/api/v1/bake-drops/" + dropID)
  ).json();
  const reservation = await request.post("/api/v1/reservations", {
    data: {
      dropID,
      windowID: details.windows[0].id,
      email: "test-" + suffix + "@example.com",
      customer: "Test Customer",
      key: crypto.randomUUID(),
      items: [{ productID, quantity: 2 }],
    },
  });
  expect(reservation.status()).toBe(201);
  const order = await reservation.json();
  const pay = await request.post("/api/v1/payments/" + order.id, {
    headers: { Authorization: "Bearer " + order.token },
  });
  expect(pay.ok()).toBeTruthy();
  const access = (await pay.json()).token;
  const guest = await request.get("/api/v1/orders/" + order.id, {
    headers: { Authorization: "Bearer " + access },
  });
  expect((await guest.json()).quantity).toBe(2);
  for (const state of ["preparing", "ready"]) {
    const r = await request.patch("/api/v1/pickups/" + order.id, {
      data: { state },
    });
    expect(r.ok()).toBeTruthy();
  }
  expect(
    (
      await request.post("/api/v1/pickups/" + order.id, {
        data: { undo: false },
      })
    ).ok(),
  ).toBeTruthy();
  const pdf = await request.get("/api/v1/labels/" + productID + "/print.pdf");
  expect(pdf.ok()).toBeTruthy();
  expect((await pdf.body()).subarray(0, 4).toString()).toBe("%PDF");
  const report = await request.get("/api/v1/analytics/" + bakeryID);
  expect((await report.json()).platformRevenue).toBe(2400);
});
