// Check the optional status command against a disposable dashboard and config.
import assert from "node:assert/strict";
import { execFile } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { promisify } from "node:util";

test("status is optional and never dispatches work", async (t) => {
  const dir = mkdtempSync(join(tmpdir(), "campaign-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const config = join(dir, "config.jsonc");
  const script = fileURLToPath(new URL("../skills/campaign/status.mjs", import.meta.url));
  const run = (id) => promisify(execFile)(process.execPath, [script, id], {
    env: { ...process.env, BACKLOG_MD_CONFIG: config },
  });
  assert.equal((await run("TASK-3.1")).stdout, "");

  let status = 200;
  const server = createServer((req, res) => {
    assert.equal(req.method, "GET");
    assert.equal(req.url, "/api/campaigns/TASK-3.1/summary");
    res.writeHead(status, { "Content-Type": "text/plain; charset=utf-8" });
    res.end("2/4 stories done\n");
  });
  server.listen(0, "127.0.0.1");
  t.after(() => server.close());
  await once(server, "listening");
  const port = server.address().port;
  writeFileSync(config, JSON.stringify({ campaign: { dashboardPort: port } }));
  await assert.rejects(run("../TASK-3.1"), /parent task ID/);
  const link = `[Campaign dashboard](http://127.0.0.1:${port}/campaigns/TASK-3.1)\n`;
  assert.equal((await run("TASK-3.1")).stdout, link + "2/4 stories done\n");
  status = 503;
  const unavailable = await run("TASK-3.1");
  assert.equal(unavailable.stdout, link);
  assert.match(unavailable.stderr, /unavailable/);
});
