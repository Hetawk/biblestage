export type BackgroundCategory = "artwork" | "photography" | "gradient";

export interface PhotoCredit {
  photographer: string;
  sourceId: string;
  sourceFilename: string;
  sourceUrl: string;
  license: string;
  licenseUrl: string;
}

export interface BackgroundPreset {
  id: string;
  label: string;
  category: BackgroundCategory;
  imageSrc?: `/backgrounds/${string}`;
  cssBackground?: string;
  credit?: PhotoCredit;
}
