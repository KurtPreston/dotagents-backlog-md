// Show an optional local dashboard link and read its one-line status once.
import { readConfig } from "../../lib/read-config.mjs";

const port = readConfig(process.env.BACKLOG_MD_CONFIG).campaign?.dashboardPort;
if (port == null) {
  process.exit(0);
}

const id = process.argv[2];
if (!Number.isInteger(port) || port < 1 || port > 65535) {
  throw new Error("Expected campaign.dashboardPort between 1 and 65535");
} else if (!id || !/^[A-Za-z][A-Za-z0-9_-]*-[0-9]+(\.[0-9]+)*$/.test(id)) {
  throw new Error("Expected a campaign parent task ID");
}

// The service is advisory. Keep the link even if a board sync is pending.
const base = `http://127.0.0.1:${port}`;
console.log(`[Campaign dashboard](${base}/campaigns/${id})`);
try {
  const response = await fetch(`${base}/api/campaigns/${id}/summary`, {
    signal: AbortSignal.timeout(2000),
    redirect: "error",
  });
  if (!response.ok || !response.headers.get("content-type")?.startsWith("text/plain")) {
    throw new Error(`unexpected dashboard response (${response.status})`);
  }
  const line = (await response.text()).trim();
  if (!line || line.length > 300 || /[\p{Cc}\p{Cf}]/u.test(line)) {
    throw new Error("expected a short, single-line summary");
  }
  console.log(line);
} catch (error) {
  console.error(`Campaign status unavailable: ${error.message}`);
}
