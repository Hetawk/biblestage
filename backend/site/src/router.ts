import {
  createRouter,
  createWebHistory,
  type Router,
  type RouterHistory,
  type RouteRecordRaw,
} from "vue-router";
import { pages } from "./seo/pages";

export const siteRoutes: RouteRecordRaw[] = [
  {
    path: pages.home.path,
    name: "home",
    component: () => import("./pages/HomePage.vue"),
    meta: { seo: pages.home },
  },
  {
    path: pages.docs.path,
    name: "docs",
    component: () => import("./pages/DocsPage.vue"),
    meta: { seo: pages.docs },
  },
  {
    path: pages.downloads.path,
    name: "downloads",
    component: () => import("./pages/DownloadsPage.vue"),
    meta: { seo: pages.downloads },
  },
  {
    path: pages.terms.path,
    name: "terms",
    component: () => import("./pages/TermsPage.vue"),
    meta: { seo: pages.terms },
  },
  {
    path: pages.privacy.path,
    name: "privacy",
    component: () => import("./pages/PrivacyPage.vue"),
    meta: { seo: pages.privacy },
  },
  {
    path: pages.support.path,
    name: "support",
    component: () => import("./pages/SupportPage.vue"),
    meta: { seo: pages.support },
  },
  {
    path: "/:pathMatch(.*)*",
    name: "not-found",
    component: () => import("./pages/NotFoundPage.vue"),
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
