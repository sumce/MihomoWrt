import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { requireWeb, withService } from "./service.mjs";
const Ajv = requireWeb("ajv/dist/2020");
const spec = JSON.parse(readFileSync("contracts/openapi/manager.json", "utf8"));
const ajv = new Ajv({ strict: false });
const schemas = Object.fromEntries(
  Object.keys(spec.components.schemas).map((name) => [
    name,
    ajv.compile({
      components: spec.components,
      $ref: "#/components/schemas/" + name,
    }),
  ]),
);
function matches(name, value) {
  const check = schemas[name];
  assert.ok(check(value), JSON.stringify(check.errors));
}
test("the actual server honors the wire contract, deletion latch, restart and edit boundaries", async () => {
  await withService(async (base, restart) => {
    async function request(method, path, body, status = 200, headers = {}) {
      const r = await fetch(base + "/api/v1/" + path, {
        method,
        headers: { "content-type": "application/json", ...headers },
        body: JSON.stringify(body),
      });
      assert.equal(r.status, status);
      const value = await r.json();
      matches(r.ok ? "State" : "Problem", value);
      assert.doesNotMatch(
        JSON.stringify(value),
        /example.invalid|external-controller|do-not-echo/,
      );
      return value;
    }
    const read = () => request("GET", "state");
    const edit = (body, status) =>
      request("PUT", "instances/prod/tunnels/tun-hk", body, status);
    const sync = (variant, status) =>
      request("POST", "samples/A", { variant }, status);
    const target = (s) => s.instances[0].tunnels[0];
    const initial = await read();
    assert.equal(initial.instances.length, 2);
    assert.deepEqual(
      initial.instances.map((i) => i.tunnels.length),
      [2, 2],
    );
    assert.equal(
      initial.sources
        .flatMap((s) => s.nodes)
        .filter((n) => n.name === "香港 01").length,
      2,
    );
    await request("GET", "state", undefined, 403, {
      origin: "https://external.invalid",
    });
    await edit(
      { revision: 1, addresses: ["192.0.2.1/30"], locked: false },
      400,
    );
    await edit({ revision: 1, addresses: ["192.0.2.1/30"], nodeId: null }, 400);
    await edit({ revision: 1, addresses: ["do-not-echo"] }, 400);
    const conflict = await edit(
      { revision: 1, addresses: ["172.19.3.2/30"] },
      409,
    );
    assert.match(conflict.message, /lab\/tun-sg/);
    const removed = await sync("removed");
    assert.equal(target(removed).locked, true);
    assert.equal(target(removed).simulatedReject, true);
    assert.equal(target(removed).guarded, true);
    assert.equal(removed.changes[0].reason, "missing");
    await sync("broken", 422);
    assert.deepEqual((await read()).sources[0].nodes, removed.sources[0].nodes);
    const restored = await sync("base");
    assert.equal(target(restored).locked, true);
    base = await restart();
    const restarted = await read();
    assert.equal(target(restarted).locked, true);
    const body = {
      revision: restarted.revision,
      addresses: ["172.19.1.1/30", "192.0.2.1/30"],
      nodeId: target(initial).nodeId,
    };
    matches("Edit", body);
    await edit({ ...body, nodeId: "unknown" }, 422);
    const manual = await edit(body);
    assert.equal(target(manual).locked, false);
    assert.equal(manual.instances[1].reloads, 0);
    await edit(body, 409);
    assert.deepEqual(target(await read()).addresses, body.addresses);
    const added = await sync("added");
    assert.equal(added.instances[0].tunnels[1].candidates.length, 3);
    assert.equal(added.instances[1].reloads, 0);
    assert.deepEqual((await sync("added")).changes, []);
  });
});
