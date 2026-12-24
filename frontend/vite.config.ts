import { defineConfig } from "vite";

export default defineConfig({
  clearScreen: false,
  resolve: {
    dedupe: ["lit"],
  },
  server: {
    port: 1425,
    strictPort: true,
  },
  build: {
    outDir: "dist",
    emptyOutDir: true,
    target: ["es2022", "chrome105", "safari15"],
    rolldownOptions: {
      output: {
        codeSplitting: {
          groups: [
            {
              name: "vendor-lustrous-icons",
              test: /node_modules\/@ghchinoy\/lustrous-lit\/dist\/icons/,
              priority: 25,
            },
            {
              name: "vendor-lustrous",
              test: /node_modules\/@ghchinoy\/lustrous-lit/,
              priority: 20,
            },
            {
              name: "vendor-lit",
              test: /node_modules\/(lit|@lit)/,
              priority: 15,
            },
          ],
        },
      },
    },
  },
});
