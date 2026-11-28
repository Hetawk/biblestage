const autoUpdateChecksKey = "biblestage.autoUpdateChecks";

export function readAutoUpdateChecks(
  storage: Pick<Storage, "getItem">,
): boolean | null {
  const preference = storage.getItem(autoUpdateChecksKey);
  if (preference === "enabled") return true;
  if (preference === "disabled") return false;
  return null;
}

export function writeAutoUpdateChecks(
  storage: Pick<Storage, "setItem">,
  enabled: boolean,
): void {
  storage.setItem(autoUpdateChecksKey, enabled ? "enabled" : "disabled");
}
