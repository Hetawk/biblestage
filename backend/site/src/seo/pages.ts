// One source for page titles and descriptions: used by the router, the build
// (static <head> per page, sitemap) and client-side navigation.
export interface PageSeo {
  path: string;
  component: string;
  title: string;
  description: string;
}

export const siteUrl = "https://biblestage.ekddigital.com";
export const shareImage = `${siteUrl}/share.jpg`;

export const pages = {
  home: {
    path: "/",
    component: "HomePage",
    title: "Bible presentation software",
    description:
      "Free-to-use desktop software from EKD Digital to prepare and present Bible passages for study, teaching and worship on macOS, Windows and Linux.",
  },
  docs: {
    path: "/docs",
    component: "DocsPage",
    title: "Documentation",
    description:
      "BibleStage guides for selecting passages, preparing a display and managing a live Bible projection.",
  },
  downloads: {
    path: "/downloads",
    component: "DownloadsPage",
    title: "Downloads",
    description:
      "Download BibleStage, free-to-use Bible presentation software for macOS (Apple Silicon and Intel), Windows and Linux.",
  },
  terms: {
    path: "/terms",
    component: "TermsPage",
    title: "Terms of Use",
    description:
      "Terms for BibleStage software and services, including the Free Use and No-Resale License.",
  },
  privacy: {
    path: "/privacy",
    component: "PrivacyPage",
    title: "Privacy",
    description:
      "How the BibleStage website and desktop app handle information and requests.",
  },
  support: {
    path: "/support",
    component: "SupportPage",
    title: "Support",
    description:
      "Contact EKD Digital about BibleStage support, product feedback, sponsorship or patronage.",
  },
} satisfies Record<string, PageSeo>;

export const notFoundPage = {
  component: "NotFoundPage",
  title: "Page not found",
  description: "The page you asked for is not on the BibleStage website.",
};

export const documentTitle = (title: string): string => `${title} | BibleStage`;
export const canonicalUrl = (path: string): string => `${siteUrl}${path}`;
