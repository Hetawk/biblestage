import type { Translation } from "../../types/bible";

const preferredAbbreviations = ["KJV", "ESV", "NIV", "NLT", "BSB"];

export function translationAbbreviation(translation: Translation): string {
  const rawAbbreviation = (
    translation.local_abbreviation
    ?? translation.abbreviation
    ?? ""
  ).trim().toUpperCase();
  if (rawAbbreviation === "NIV11") return "NIV";
  if (rawAbbreviation === "NIVUK11") return "NIVUK";
  return rawAbbreviation;
}

export function mergeTranslations(
  onlineTranslations: Translation[],
  installedTranslations: Translation[],
): Translation[] {
  const installedByAbbreviation = new Map(
    installedTranslations
      .map((translation) => [translationAbbreviation(translation), translation] as const)
      .filter(([key]) => key !== ""),
  );
  const onlineAbbreviations = new Set(
    onlineTranslations.map(translationAbbreviation).filter((value) => value !== ""),
  );
  const merged = onlineTranslations.map(
    (translation) => installedByAbbreviation.get(translationAbbreviation(translation)) ?? translation,
  );

  for (const translation of installedTranslations) {
    const key = translationAbbreviation(translation);
    if (key === "" || !onlineAbbreviations.has(key)) {
      merged.push(translation);
    }
  }

  return merged
    .map((translation, index) => ({ translation, index }))
    .sort((left, right) => {
      const leftOrder = preferredAbbreviations.indexOf(translationAbbreviation(left.translation));
      const rightOrder = preferredAbbreviations.indexOf(translationAbbreviation(right.translation));
      const normalizedLeft = leftOrder < 0 ? preferredAbbreviations.length : leftOrder;
      const normalizedRight = rightOrder < 0 ? preferredAbbreviations.length : rightOrder;
      return normalizedLeft - normalizedRight || left.index - right.index;
    })
    .map(({ translation }) => translation);
}
