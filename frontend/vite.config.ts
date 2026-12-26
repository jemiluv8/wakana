import tailwindcss from "@tailwindcss/vite";
import { tanstackStart } from "@tanstack/react-start/plugin/vite";
import viteReact from "@vitejs/plugin-react";
import { nitro } from "nitro/vite";
import { defineConfig } from "vite";

export default defineConfig({
  server: {
    port: 3000,
  },
  resolve: {
    tsconfigPaths: true,
  },
  optimizeDeps: {
    include: ["react-day-picker"],
  },
  plugins: [
    // basicSsl(),
    tailwindcss(),
    tanstackStart(),
    viteReact(),
    nitro({ preset: "aws_amplify" }),
  ],
});
