import { readFileSync } from "node:fs";

const routerPath = "api/internal/router/router.go";
const openapiPath = "api/openapi.yaml";

const routerSource = readFileSync(routerPath, "utf8");
const groups = new Map();
const routerOps = new Set();

function toOpenAPIPath(path) {
  return path.replace(/:([A-Za-z0-9_]+)/g, "{$1}");
}

for (const line of routerSource.split("\n")) {
  const groupMatch = line.match(/^\s*(\w+)\s*:=\s*(\w+)\.Group\("([^"]*)"\)/);
  if (groupMatch) {
    const parentPrefix = groups.get(groupMatch[2]) ?? "";
    groups.set(groupMatch[1], parentPrefix + groupMatch[3]);
  }
  const routeMatch = line.match(/^\s*(\w+)\.(GET|POST|PUT|PATCH|DELETE)\("([^"]+)"/);
  if (routeMatch) {
    const prefix = groups.get(routeMatch[1]) ?? "";
    routerOps.add(`${routeMatch[2]} ${toOpenAPIPath(prefix + routeMatch[3])}`);
  }
}

const openapiLines = readFileSync(openapiPath, "utf8").split("\n");
const specOps = new Set();
let inPaths = false;
let currentPath = null;
for (const line of openapiLines) {
  if (/^paths:\s*$/.test(line)) {
    inPaths = true;
    continue;
  }
  if (/^\S/.test(line) && !/^paths:\s*$/.test(line)) {
    inPaths = false;
    currentPath = null;
  }
  if (!inPaths) continue;
  const pathMatch = line.match(/^  (\/[^:]+):\s*$/);
  if (pathMatch) {
    currentPath = pathMatch[1];
    continue;
  }
  const methodMatch = line.match(/^    (get|post|put|patch|delete):\s*$/);
  if (methodMatch && currentPath) {
    specOps.add(`${methodMatch[1].toUpperCase()} ${currentPath}`);
  }
}

const missingInSpec = [...routerOps].filter((op) => !specOps.has(op)).sort();
const missingInRouter = [...specOps].filter((op) => !routerOps.has(op)).sort();

console.log(`OpenAPI coverage: ${specOps.size - missingInSpec.length}/${routerOps.size} route terdaftar.`);
if (missingInSpec.length > 0) {
  console.error("Route router belum ada di OpenAPI:");
  for (const op of missingInSpec) console.error(`  - ${op}`);
}
if (missingInRouter.length > 0) {
  console.error("Operasi OpenAPI tidak ada di router:");
  for (const op of missingInRouter) console.error(`  - ${op}`);
}
if (missingInSpec.length > 0 || missingInRouter.length > 0) {
  process.exit(1);
}
