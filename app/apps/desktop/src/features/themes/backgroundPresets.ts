export interface BackgroundPreset {
  id: string;
  label: string;
  imageSrc?: string;
  cssBackground?: string;
}

export const backgroundPresets: BackgroundPreset[] = [
  {
    id: "mountain-dawn",
    label: "Mountain dawn",
    imageSrc: "/backgrounds/mountain-dawn.svg",
  },
  {
    id: "olive-grove",
    label: "Olive grove",
    imageSrc: "/backgrounds/olive-grove.svg",
  },
  {
    id: "deep-ocean",
    label: "Deep ocean",
    imageSrc: "/backgrounds/deep-ocean.svg",
  },
  {
    id: "midnight-aurora",
    label: "Midnight aurora",
    imageSrc: "/backgrounds/midnight-aurora.svg",
  },
  {
    id: "desert-dusk",
    label: "Desert dusk",
    imageSrc: "/backgrounds/desert-dusk.svg",
  },
  {
    id: "sanctuary-glow",
    label: "Sanctuary glow",
    imageSrc: "/backgrounds/sanctuary-glow.svg",
  },
  {
    id: "royal-blue-gradient",
    label: "Royal blue",
    cssBackground: "linear-gradient(135deg, #0d1b2a 0%, #183b5b 52%, #101a2d 100%)",
  },
  {
    id: "evergreen-gradient",
    label: "Evergreen",
    cssBackground: "radial-gradient(ellipse at 75% 15%, #455b48 0%, #263b32 38%, #111c1b 100%)",
  },
  {
    id: "plum-gradient",
    label: "Plum",
    cssBackground: "radial-gradient(ellipse at 70% 20%, #5b3547 0%, #332632 45%, #17191f 100%)",
  },
];
