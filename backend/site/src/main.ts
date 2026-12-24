import { createApp } from "vue";
import App from "./App.vue";
import { createSiteRouter } from "./router";
import "./style.css";

const router = createSiteRouter();
const app = createApp(App).use(router);

// Mount once the page's chunk has loaded, so the footer is not drawn under the
// header first and then pushed down (layout shift).
router.isReady().finally(() => app.mount("#app"));
