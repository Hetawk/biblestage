const unpublishedManifestMessage = "Could not fetch a valid release JSON from the remote";

export function isUnpublishedUpdateManifestError(message: string): boolean {
  return message === unpublishedManifestMessage;
}
