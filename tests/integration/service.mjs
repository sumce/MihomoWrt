import { spawn } from "node:child_process";
import { once } from "node:events";
import { createRequire } from "node:module";
import { createInterface } from "node:readline";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
export const requireWeb = createRequire(
  new URL("../../web/package.json", import.meta.url),
);

export async function withService(callback) {
  const dir = await mkdtemp(join(tmpdir(), "mihomo-demo-"));
  let proc;
  async function stop() {
    if (!proc || proc.exitCode !== null || proc.signalCode !== null) return;
    const closed = once(proc, "exit");
    proc.kill("SIGTERM");
    await closed;
  }
  async function restart() {
    await stop();
    proc = spawn(
      "./build/manager",
      ["-port", "0", "-state", join(dir, "demo.json")],
      { stdio: ["ignore", "ignore", "pipe"] },
    );
    const log = createInterface({ input: proc.stderr });
    const ready = once(log, "line", { signal: AbortSignal.timeout(5000) });
    const [line] = await Promise.race([
      ready,
      once(proc, "exit").then(() => {
        throw new Error("manager exited before ready");
      }),
    ]);
    const { url } = JSON.parse(line);
    if (!/^http:\/\/127\.0\.0\.1:\d+$/.test(url))
      throw new Error("unexpected manager endpoint");
    return url;
  }
  try {
    await callback(await restart(), restart);
  } finally {
    await stop();
    await rm(dir, { recursive: true, force: true });
  }
}
