import { describe, expect, it } from "vitest";
import { formatMoney } from "./money";
describe("formatMoney", () => {
  it("formats integer minor units", () => {
    expect(formatMoney(1200)).toBe("$12.00");
    expect(formatMoney(125)).toBe("$1.25");
  });
});
