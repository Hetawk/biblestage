import type { Translation } from "../../types/bible";

const preferredAbbreviations = ["KJV", "ESV", "NIV", "NLT", "BSB"];

function abbreviation(translation: Translation): string {
  return (
    translation.local_abbreviation
    ?? translation.abbreviation
    ?? ""
  ).trim().toUpperCase();
}

export function mergeTranslations(
  onlineTranslations: Translation[],
  installedTranslations: Translation[],
): Translation[] {
  const installedByAbbreviation = new Map(
    installedTranslations
      .map((translation) => [abbreviation(translation), translation] as const)
      .filter(([key]) => key !== ""),
  );
  const onlineAbbreviations = new Set(
    onlineTranslations.map(abbreviation).filter((value) => value !== ""),
  );
  const merged = onlineTranslations.map(
    (translation) => installedByAbbreviation.get(abbreviation(translation)) ?? translation,
  );

  for (const translation of installedTranslations) {
    const key = abbreviation(translation);
    if (key === "" || !onlineAbbreviations.has(key)) {
      merged.push(translation);
    }
  }

  return merged
    .map((translation, index) => ({ translation, index }))
    .sort((left, right) => {
      const leftOrder = preferredAbbreviations.indexOf(abbreviation(left.translation));
      const rightOrder = preferredAbbreviations.indexOf(abbreviation(right.translation));
      const normalizedLeft = leftOrder < 0 ? preferredAbbreviations.length : leftOrder;
      const normalizedRight = rightOrder < 0 ? preferredAbbreviations.length : rightOrder;
      return normalizedLeft - normalizedRight || left.index - right.index;
    })
    .map(({ translation }) => translation);
}
