/// <reference types="vitest/config" />
import { mkdirSync, writeFileSync } from "node:fs";
import path from "node:path";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig, type Plugin } from "vite";

// Keep web/dist/.gitkeep tracked so a fresh clone can compile the Go embed
// package before the frontend has been built for the first time.
function keepDistMarker(): Plugin {
  return {
    name: "keep-dist-marker",
    closeBundle() {
      mkdirSync("dist", { recursive: true });
      writeFileSync("dist/.gitkeep", "");
    },
  };
}

export default defineConfig({
  plugins: [react(), tailwindcss(), keepDistMarker()],
  resolve: {
    alias: { "@": path.resolve(import.meta.dirname, "./src") },
  },
  server: {
    port: 5173,
    proxy: {
      "/api": {
        target: "http://localhost:8080",
        ws: true,
        changeOrigin: false,
      },
    },
  },
  build: {
    target: "es2022",
    sourcemap: false,
    chunkSizeWarningLimit: 1500,
  },
  test: {
    environment: "jsdom",
    globals: true,
    include: ["src/**/*.test.{ts,tsx}"],
    setupFiles: ["./src/test/setup.ts"],
    css: true,
  },
});
