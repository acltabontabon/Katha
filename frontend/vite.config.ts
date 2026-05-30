import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react()],
  // Production build is copied into the Spring Boot static dir so the backend serves the SPA.
  build: {
    outDir: "../katha-server/src/main/resources/static",
    emptyOutDir: true,
  },
  server: {
    // Dev: proxy API + SSE calls to the Spring Boot backend.
    proxy: {
      "/api": {
        target: "http://127.0.0.1:8765",
        changeOrigin: true,
      },
    },
  },
  test: {
    environment: "node",
    globals: false,
  },
});
