// Read the plugin's config.jsonc and print its settings as shell assignments for `eval`.
// Usage: node lib/config.mjs [CONFIG_PATH]   (default: config.jsonc in the plugin folder)
import { homedir } from "node:os";
import { readConfig } from "./read-config.mjs";

// Quote a value for safe use in a POSIX shell assignment
function shellQuote(value) {
  return `'${String(value).replaceAll("'", `'\\''`)}'`;
}

const config = readConfig(process.argv[2]);

// Print the sync settings with their defaults
const sync = config.sync ?? {};
console.log(`SYNC_ENABLED=${shellQuote(sync.enabled === true)}`);
console.log(`SYNC_REMOTE=${shellQuote(sync.remote ?? "")}`);
console.log(`SYNC_BRANCH=${shellQuote(sync.branch || "main")}`);

// Print the web board settings with their defaults
const browser = config.browser ?? {};
console.log(`BROWSER_ENABLED=${shellQuote(browser.enabled !== false)}`);
console.log(`BROWSER_PORT=${shellQuote(Number(browser.port) || 6420)}`);
console.log(`BROWSER_EXECUTABLE=${shellQuote((browser.executable || "backlog").replace(/^~(?=\/|$)/, homedir()))}`);

// Print the DAG cockpit settings with their defaults
const cockpit = config.cockpit ?? {};
console.log(`COCKPIT_ENABLED=${shellQuote(cockpit.enabled !== false)}`);
console.log(`COCKPIT_PORT=${shellQuote(Number(cockpit.port) || 6421)}`);
