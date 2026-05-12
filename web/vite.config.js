import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/login": "http://localhost:8080",
      "/register": "http://localhost:8080",
      "/articles": "http://localhost:8080",
      "/comments": "http://localhost:8080",
      "/upload": "http://localhost:8080",
      "/uploads": "http://localhost:8080",
    },
  },
  build: {
    outDir: "dist",
    emptyOutDir: true,
  },
});
