import { spawnSync } from "node:child_process";
import { mkdtempSync, mkdirSync, rmSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { tmpdir } from "node:os";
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
rmSync(outputPath, { force: true });
try {
  if (target.universal) {
    const temporaryDirectory = mkdtempSync(join(tmpdir(), "biblestage-sidecar-"));
    try {
      const armPath = join(temporaryDirectory, "sidecar-arm64");
      const intelPath = join(temporaryDirectory, "sidecar-amd64");
      buildSidecar("arm64", armPath);
      buildSidecar("amd64", intelPath);
      runCommand("xcrun", [
        "lipo",
        "-create",
        armPath,
        intelPath,
        "-output",
        outputPath,
      ]);
    } finally {
      rmSync(temporaryDirectory, { recursive: true, force: true });
    }
    console.log("Built universal Go sidecar for darwin/arm64 and darwin/amd64.");
  } else {
    buildSidecar(target.goarch, outputPath);
    console.log(`Built Go sidecar for ${target.goos}/${target.goarch}.`);
  }
} catch (error) {
  console.error(error instanceof Error ? error.message : "Could not build the Go sidecar.");
  process.exitCode = 1;
}

function buildSidecar(goarch, destination) {
  runCommand("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", destination, "./cmd/sidecar"], {
    cwd: backendDirectory,
    env: {
      ...process.env,
      CGO_ENABLED: "0",
      GOARCH: goarch,
      GOOS: target.goos,
    },
  });
}

function runCommand(command, args, options = {}) {
  const result = spawnSync(command, args, {
    ...options,
    stdio: "inherit",
  });
  if (result.error) throw new Error(`Could not run ${command}: ${result.error.message}`);
  if (result.status !== 0) {
    throw new Error(`${command} exited with status ${result.status ?? "unknown"}.`);
  }
}

function targetPlatform(triple) {
  if (triple) {
    if (triple === "universal-apple-darwin") {
      return { goos: "darwin", goarch: "", universal: true };
    }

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
    if (goos && goarch) return { goos, goarch, universal: false };
    throw new Error(`Unsupported Go sidecar target triple: ${triple}`);
  }

  const goosByPlatform = { darwin: "darwin", linux: "linux", win32: "windows" };
  const goarchByPlatform = { arm64: "arm64", x64: "amd64" };
  const goos = goosByPlatform[process.platform];
  const goarch = goarchByPlatform[process.arch];
  if (!goos || !goarch) {
    throw new Error(`Unsupported Go sidecar host: ${process.platform}/${process.arch}`);
  }
  return { goos, goarch, universal: false };
}
