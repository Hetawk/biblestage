import { createApp } from "vue";
import App from "./App.vue";
import { createSiteRouter } from "./router";
import "./style.css";

createApp(App).use(createSiteRouter()).mount("#app");
