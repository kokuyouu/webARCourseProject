import { cp, mkdir, rm } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import path from "node:path";

const root = fileURLToPath(new URL("../", import.meta.url));
const dist = path.join(root, "dist");
const three = path.join(root, "node_modules", "three");
const library = path.join(dist, "lib", "three");

await rm(dist, { recursive: true, force: true });
await cp(path.join(root, "docs"), dist, { recursive: true });
await mkdir(library, { recursive: true });
for (const file of ["three.module.min.js", "three.core.min.js"]) {
  await cp(path.join(three, "build", file), path.join(library, file));
}
await cp(path.join(three, "LICENSE"), path.join(library, "LICENSE"));
