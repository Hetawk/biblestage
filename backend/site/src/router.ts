import {
  createRouter,
  createWebHistory,
  type Router,
  type RouterHistory,
  type RouteRecordRaw,
} from "vue-router";

export const siteRoutes: RouteRecordRaw[] = [
  {
    path: "/",
    name: "home",
    component: () => import("./pages/HomePage.vue"),
    meta: { title: "Bible presentation software" },
  },
  {
    path: "/docs",
    name: "docs",
    component: () => import("./pages/DocsPage.vue"),
    meta: { title: "Documentation" },
  },
  {
    path: "/downloads",
    name: "downloads",
    component: () => import("./pages/DownloadsPage.vue"),
    meta: { title: "Downloads" },
  },
  {
    path: "/terms",
    name: "terms",
    component: () => import("./pages/TermsPage.vue"),
    meta: { title: "Terms of Use" },
  },
  {
    path: "/privacy",
    name: "privacy",
    component: () => import("./pages/PrivacyPage.vue"),
    meta: { title: "Privacy" },
  },
  {
    path: "/support",
    name: "support",
    component: () => import("./pages/SupportPage.vue"),
    meta: { title: "Support" },
  },
  {
    path: "/:pathMatch(.*)*",
    name: "not-found",
    component: () => import("./pages/NotFoundPage.vue"),
    meta: { title: "Page not found" },
  },
];

export function createSiteRouter(history: RouterHistory = createWebHistory()): Router {
  return createRouter({
    history,
    routes: siteRoutes,
    scrollBehavior(to, _from, savedPosition) {
      if (to.hash) {
        return { el: to.hash, behavior: "smooth" };
      }
      return savedPosition ?? { top: 0 };
    },
  });
}
