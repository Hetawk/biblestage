import { spawnSync } from "node:child_process";
import { mkdirSync, rmSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const scriptDirectory = dirname(fileURLToPath(import.meta.url));
const desktopDirectory = resolve(scriptDirectory, "..");
const projectDirectory = resolve(desktopDirectory, "../../..");
const backendDirectory = join(projectDirectory, "backend");
const outputDirectory = join(desktopDirectory, "src-tauri", "resources", "sidecar");
const target = targetPlatform(process.env.TAURI_ENV_TARGET_TRIPLE);
const executableName = target.goos === "windows"
  ? "biblestage-sidecar.exe"
  : "biblestage-sidecar";
const outputPath = join(outputDirectory, executableName);
const otherExecutableName = target.goos === "windows"
  ? "biblestage-sidecar"
  : "biblestage-sidecar.exe";

mkdirSync(outputDirectory, { recursive: true, mode: 0o700 });
rmSync(join(outputDirectory, otherExecutableName), { force: true });
const result = spawnSync(
  "go",
  ["build", "-trimpath", "-o", outputPath, "./cmd/sidecar"],
  {
    cwd: backendDirectory,
    env: {
      ...process.env,
      CGO_ENABLED: "0",
      GOARCH: target.goarch,
      GOOS: target.goos,
    },
    stdio: "inherit",
  },
);

if (result.error) {
  console.error(`Could not build the Go sidecar: ${result.error.message}`);
  process.exit(1);
}
if (result.status !== 0) {
  process.exit(result.status ?? 1);
}
console.log(`Built Go sidecar for ${target.goos}/${target.goarch}.`);

function targetPlatform(triple) {
  if (triple) {
    const goos = triple.includes("apple-darwin")
      ? "darwin"
      : triple.includes("windows")
        ? "windows"
        : triple.includes("linux")
          ? "linux"
          : "";
    const goarch = triple.startsWith("x86_64")
      ? "amd64"
      : triple.startsWith("aarch64")
        ? "arm64"
        : "";
    if (goos && goarch) return { goos, goarch };
    throw new Error(`Unsupported Go sidecar target triple: ${triple}`);
  }

  const goosByPlatform = { darwin: "darwin", linux: "linux", win32: "windows" };
  const goarchByPlatform = { arm64: "arm64", x64: "amd64" };
  const goos = goosByPlatform[process.platform];
  const goarch = goarchByPlatform[process.arch];
  if (!goos || !goarch) {
    throw new Error(`Unsupported Go sidecar host: ${process.platform}/${process.arch}`);
  }
  return { goos, goarch };
}
