import type { BackgroundPreset } from "./types";

const unsplashLicenseUrl = "https://unsplash.com/license";

function photo(
  id: string,
  label: string,
  file: string,
  photographer: string,
  sourceId: string,
): BackgroundPreset {
  return {
    id,
    label,
    category: "photography",
    imageSrc: `/backgrounds/photos/${file}`,
    credit: {
      photographer,
      sourceId,
      sourceFilename: file.replace(/\.webp$/, ".jpg"),
      sourceUrl: `https://unsplash.com/photos/${sourceId}`,
      license: "Unsplash License",
      licenseUrl: unsplashLicenseUrl,
    },
  };
}

export const photographyBackgrounds: BackgroundPreset[] = [
  photo("quiet-waters", "Scripture by water", "quiet-waters-scripture.webp", "Aaron Burden", "535Npq1wFG8"),
  photo("storm-clouds", "Storm clouds", "storm-clouds.webp", "Alex Plesovskich", "tJzAUeNygwA"),
  photo("ancient-ruins", "Ancient ruins", "ancient-ruins.webp", "Arthur Yeti", "-zoe4nviem4"),
  photo("ember-sky", "Ember sky", "ember-sky.webp", "Arto Marttinen", "fHXP17AxOEk"),
  photo("sunrise-rays", "Sunrise rays", "sunrise-rays.webp", "Ben Vaughn", "wo1kWAsgRU4"),
  photo("storm-over-water", "Storm over water", "storm-over-water.webp", "Chris Barbalis", "ZfxwSHT6smI"),
  photo("stone-sanctuary", "Stone sanctuary", "stone-sanctuary.webp", "Dhaval Parmar", "Z5mBkiBPlIs"),
  photo("open-scripture", "Open scripture", "open-scripture.webp", "Ioann Mark Kuznietsov", "USS2u1-98io"),
  photo("quiet-reading", "Quiet reading", "quiet-reading.webp", "Jannis Nobauer", "qls4Edt9UbE"),
  photo("deep-teal-clouds", "Deep teal clouds", "deep-teal-clouds.webp", "Jeremy Bishop", "G9i_plbfDgk"),
  photo("golden-horizon", "Golden horizon", "golden-horizon.webp", "Johannes Plenio", "Fem4uCQ7VEg"),
  photo("mountain-storm", "Mountain storm", "mountain-storm.webp", "Kelly Sikkema", "7PCW3MAinSc"),
  photo("rose-clouds", "Rose clouds", "rose-clouds.webp", "Leonardo Yip", "NcWnJmeVtcw"),
  photo("golden-light", "Golden light", "golden-light.webp", "Liu Jiawei", "kKwpHgzvsS8"),
  photo("radiant-sky", "Radiant sky", "radiant-sky.webp", "Liu Jiawei", "uLU5ckxj64c"),
  photo("blue-hour-clouds", "Blue hour clouds", "blue-hour-clouds.webp", "Luca Bravo", "cs6Omgsf0fU"),
  photo("moonlit-clouds", "Moonlit clouds", "moonlit-clouds.webp", "Mert Atakan", "HXRp9prmVX4"),
  photo("storm-break", "Storm break", "storm-break.webp", "Paul Csogi", "wgLPy2YBXuc"),
  photo("silver-clouds", "Silver clouds", "silver-clouds.webp", "Paul Zoetemeijer", "AtxeOe04PQ8"),
  photo("bible-in-hands", "Bible in hands", "bible-in-hands.webp", "Priscilla Du Preez", "A5ORfo8CM1E"),
  photo("reader-in-forest", "Reader in forest", "reader-in-forest.webp", "Rod Long", "DRgrzQQsJDA"),
];
