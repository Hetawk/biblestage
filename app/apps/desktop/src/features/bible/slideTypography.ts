const MIN_SLIDE_FONT_SIZE = 48;
const MAX_SLIDE_FONT_SIZE = 120;

export function findMaxFittingFontSize(
  requestedSize: number,
  minimumSize: number,
  fits: (fontSize: number) => boolean,
): number | null {
  if (
    !Number.isFinite(requestedSize)
    || !Number.isFinite(minimumSize)
    || minimumSize < 1
    || requestedSize < minimumSize
  ) {
    return null;
  }

  let low = Math.ceil(minimumSize);
  let high = Math.floor(requestedSize);
  let bestFit: number | null = null;

  while (low <= high) {
    const candidate = Math.floor((low + high) / 2);
    if (fits(candidate)) {
      bestFit = candidate;
      low = candidate + 1;
    } else {
      high = candidate - 1;
    }
  }

  return bestFit;
}

export function fitSlideFontSize(contents: Array<string | undefined>): number {
  const wordCount = contents.reduce((total, content) => {
    const text = (content ?? "")
      .replace(/<[^>]*>/g, " ")
      .replace(/&nbsp;|&#160;/gi, " ")
      .normalize("NFKC")
      .trim();
    return total + (text ? text.split(/\s+/u).length : 0);
  }, 0);

  if (wordCount <= 12) return MAX_SLIDE_FONT_SIZE;
  if (wordCount <= 24) return 108;
  if (wordCount <= 40) return 96;
  if (wordCount <= 60) return 84;
  if (wordCount <= 90) return 72;
  if (wordCount <= 130) return 60;
  if (wordCount <= 180) return 54;
  return MIN_SLIDE_FONT_SIZE;
}
