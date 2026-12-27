import { defineConfig } from "vite";

// During development, send API calls to a locally running API.
export default defineConfig({
  server: { proxy: { "/api": "http://localhost:8080" } },
});
