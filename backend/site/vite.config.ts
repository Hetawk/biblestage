import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import tailwindcss from "@tailwindcss/vite";
import { seoPlugin } from "./seo-plugin.ts";

export default defineConfig({
  plugins: [vue(), tailwindcss(), seoPlugin()],
  build: {
    outDir: "../internal/website/dist",
    emptyOutDir: true,
  },
  server: {
    host: "127.0.0.1",
    port: 1422,
    strictPort: true,
  },
});
