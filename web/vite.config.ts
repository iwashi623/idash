import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// 開発時は Go サーバー(:9000)に /api を流す。ビルド物は Go に埋め込まれる(web/dist)。
export default defineConfig({
  plugins: [react()],
  build: { outDir: "dist", emptyOutDir: false },
  server: { proxy: { "/api": "http://127.0.0.1:9000" } },
});
