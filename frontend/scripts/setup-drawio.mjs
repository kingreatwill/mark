import { createWriteStream } from "node:fs";
import {
  access,
  cp,
  mkdir,
  readdir,
  rm,
  stat
} from "node:fs/promises";
import { Readable } from "node:stream";
import { pipeline } from "node:stream/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { execFile } from "node:child_process";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);
const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const projectRoot = path.resolve(scriptDir, "..");
const targetDir = path.resolve(projectRoot, "public/drawio");

const customSource = process.env.MARK_DRAWIO_WEBAPP;
const skipDownload = process.env.MARK_DRAWIO_SKIP === "1";
const forceDownload = process.env.MARK_DRAWIO_FORCE === "1";
const targetIndex = path.resolve(targetDir, "index.html");
if (customSource) {
  await access(customSource);
  await rm(targetDir, { recursive: true, force: true });
  await mkdir(targetDir, { recursive: true });
  await cp(customSource, targetDir, { recursive: true });
  process.stdout.write(`drawio assets copied from ${customSource}\n`);
  process.exit(0);
}
if (skipDownload) {
  process.stdout.write("drawio download skipped (MARK_DRAWIO_SKIP=1)\n");
  process.exit(0);
}
if (!forceDownload) {
  try {
    await stat(targetIndex);
    process.stdout.write("drawio assets already exist, skip download\n");
    process.exit(0);
  } catch {
    // continue to download
  }
}

const cacheDir = path.resolve(projectRoot, ".cache");
const archivePath = path.resolve(cacheDir, "drawio-dev.tar.gz");
const extractDir = path.resolve(cacheDir, "drawio-src");
const defaultUrls = [
  "https://gitee.com/mirrors/drawio/repository/archive/dev.tar.gz",
  "https://github.com/jgraph/drawio/archive/refs/heads/dev.tar.gz"
];
const envUrls = process.env.MARK_DRAWIO_URLS;
const downloadUrls = envUrls
  ? envUrls.split(",").map((value) => value.trim()).filter(Boolean)
  : defaultUrls;

await mkdir(cacheDir, { recursive: true });
if (!forceDownload) {
  try {
    const archiveStat = await stat(archivePath);
    if (archiveStat.size > 0) {
      process.stdout.write("using cached drawio archive\n");
    } else {
      await rm(archivePath, { force: true });
    }
  } catch {
    // no cache
  }
}
await rm(extractDir, { recursive: true, force: true });
await mkdir(extractDir, { recursive: true });

let downloaded = false;
try {
  await stat(archivePath);
  downloaded = true;
} catch {
  for (const url of downloadUrls) {
    process.stdout.write(`downloading drawio webapp from ${url}...\n`);
    const controller = new AbortController();
    const timeoutId = setTimeout(() => controller.abort(), 60_000);
    try {
      const response = await fetch(url, { signal: controller.signal });
      clearTimeout(timeoutId);
      if (!response.ok) {
        process.stdout.write(`download failed: ${response.status}\n`);
        continue;
      }
      if (!response.body) {
        process.stdout.write("download failed: empty body\n");
        continue;
      }
      await pipeline(
        Readable.fromWeb(response.body),
        createWriteStream(archivePath)
      );
      downloaded = true;
      break;
    } catch (error) {
      clearTimeout(timeoutId);
      process.stdout.write(`download error: ${error}\n`);
    }
  }
  if (!downloaded) {
    throw new Error("failed to download drawio webapp from all sources");
  }
}

await execFileAsync("tar", ["-xzf", archivePath, "-C", extractDir]);

const [rootDir] = await readdir(extractDir);
if (!rootDir) {
  throw new Error("drawio archive is empty");
}
const webappDir = path.resolve(extractDir, rootDir, "src/main/webapp");
await stat(webappDir);

await rm(targetDir, { recursive: true, force: true });
await mkdir(targetDir, { recursive: true });
await cp(webappDir, targetDir, { recursive: true });
process.stdout.write("drawio assets copied to public/drawio\n");
