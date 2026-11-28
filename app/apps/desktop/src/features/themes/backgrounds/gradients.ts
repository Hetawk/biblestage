import type { BackgroundPreset } from "./types";

export const gradientBackgrounds: BackgroundPreset[] = [
  {
    id: "royal-blue-gradient",
    label: "Royal blue",
    category: "gradient",
    cssBackground: "linear-gradient(135deg, #0d1b2a 0%, #183b5b 52%, #101a2d 100%)",
  },
  {
    id: "evergreen-gradient",
    label: "Evergreen",
    category: "gradient",
    cssBackground: "radial-gradient(ellipse at 75% 15%, #455b48 0%, #263b32 38%, #111c1b 100%)",
  },
  {
    id: "plum-gradient",
    label: "Plum",
    category: "gradient",
    cssBackground: "radial-gradient(ellipse at 70% 20%, #5b3547 0%, #332632 45%, #17191f 100%)",
  },
];
