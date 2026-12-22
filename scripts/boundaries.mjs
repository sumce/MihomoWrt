// Check production edges, including forbidden standard library dependencies.
// Test packages may compose the graph with fixtures.
import { execFileSync } from "node:child_process";
import assert from "node:assert/strict";
const prefix = "github.com/sumce/MihomoWrt/backend/";
const allowed = {
  domain: [],
  compiler: ["domain"],
  subscription: ["domain", "go.yaml.in/yaml/v3"],
  application: ["domain", "compiler", "subscription"],
  "adapters/checkpoint": ["application"],
  "adapters/samples": ["application", "domain", "subscription"],
  "adapters/mihomo": ["domain", "compiler"],
  "adapters/openwrt": ["domain"],
  "transport/http": ["domain", "application", "subscription"],
};
const lines = execFileSync(
  "go",
  ["list", "-f", '{{.ImportPath}} {{join .Imports " "}}', "./..."],
  { cwd: "backend", encoding: "utf8" },
)
  .trim()
  .split("\n");
for (const line of lines) {
  const [full, ...imports] = line.split(" ");
  const from = full.replace(prefix + "internal/", "");
  if (full === prefix + "cmd/manager") continue;
  assert.ok(Object.hasOwn(allowed, from), "declare package ownership: " + from);
  for (const path of imports) {
    const to = path.replace(prefix + "internal/", "");
    const stdlib = !path.split("/")[0].includes(".");
    if (stdlib) {
      if (["domain", "compiler", "subscription"].includes(from))
        assert.ok(
          !/^(os|syscall|database|io\/fs|net)(\/|$)/.test(path) ||
            path === "net/netip",
          from + " must stay pure: " + path,
        );
      continue;
    }
    assert.ok(allowed[from].includes(to), from + " cannot import " + to);
  }
}
console.log(lines.length + " Go packages, no forbidden imports");

// Type-only cycles can hide coupling as well. Inspect SFC script blocks and
// TypeScript files without requiring a browser or introducing a graph package.
import { createRequire } from "node:module";
import { readdirSync, readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
const ts = createRequire(new URL("../web/package.json", import.meta.url))(
  "typescript",
);
const root = resolve("web/src");
const files = readdirSync(root, { recursive: true }).filter((f) =>
  /\.(vue|ts)$/.test(f),
);
const edges = new Map();
for (const file of files) {
  const name = resolve(root, file);
  const source = readFileSync(name, "utf8");
  const script = file.endsWith(".vue")
    ? [...source.matchAll(/<script\b[^>]*>([\s\S]*?)<\/script>/g)]
        .map((m) => m[1])
        .join("\n")
    : source;
  const targets = ts
    .preProcessFile(script)
    .importedFiles.map((r) => r.fileName)
    .filter((r) => r.startsWith(".") && !r.endsWith(".css"))
    .map((r) => resolve(dirname(name), /\.(ts|vue)$/.test(r) ? r : r + ".ts"));
  edges.set(name, targets);
}
const checked = new Set();
function visit(file, stack) {
  if (checked.has(file)) return;
  assert.ok(
    !stack.includes(file),
    "import cycle: " + [...stack, file].join(" -> "),
  );
  assert.ok(edges.has(file), "unresolved local module: " + file);
  for (const dep of edges.get(file)) visit(dep, [...stack, file]);
  checked.add(file);
}
for (const file of edges.keys()) visit(file, []);
console.log(
  checked.size + " Vue and TypeScript modules, no local import cycles",
);
