import { artworkBackgrounds } from "./backgrounds/artwork";
import { gradientBackgrounds } from "./backgrounds/gradients";
import { photographyBackgrounds } from "./backgrounds/photography";

export type { BackgroundCategory, BackgroundPreset, PhotoCredit } from "./backgrounds/types";

export const backgroundPresets = [
  ...artworkBackgrounds,
  ...photographyBackgrounds,
  ...gradientBackgrounds,
];
