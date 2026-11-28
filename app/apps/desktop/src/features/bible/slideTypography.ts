const MIN_SLIDE_FONT_SIZE = 16;
const MAX_SLIDE_FONT_SIZE = 40;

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
  if (wordCount <= 24) return 36;
  if (wordCount <= 40) return 32;
  if (wordCount <= 60) return 28;
  if (wordCount <= 90) return 24;
  if (wordCount <= 130) return 20;
  if (wordCount <= 180) return 18;
  return MIN_SLIDE_FONT_SIZE;
}
