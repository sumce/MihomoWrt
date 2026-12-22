import test from "node:test";
import assert from "node:assert/strict";
import { addressIssue } from "./validate.ts";
test("CIDR list accepts multiple addresses and preserves their order", () => {
  const rows = ["172.19.1.1/30", "192.0.2.5/32"];
  assert.equal(addressIssue(rows), "");
  assert.deepEqual(rows, ["172.19.1.1/30", "192.0.2.5/32"]);
});
test("invalid entries return field-level feedback", () => {
  for (const value of [
    "257.1.1.1/24",
    "10.1.2/26",
    "10.0.0.01/24",
    "::1/128",
    "10.0.0.1/33",
    "10.0.0.1/24/x",
    "",
  ])
    assert.match(addressIssue(["172.19.1.1/30", value]), /第 2 项/);
  assert.match(addressIssue(["192.0.2.1/30", "192.0.2.1/30"]), /重复/);
});
