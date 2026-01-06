import { defineConfig } from "@hey-api/openapi-ts"

export default defineConfig({
  input: "../openapi.yaml",
  output: "./src/lib/api/gen",
  plugins: [
    "@hey-api/typescript",
    {
      asClass: false,
      name: "@hey-api/sdk",
    },
    {
      name: "@hey-api/client-fetch",
      runtimeConfigPath: "../openapi.config.ts",
    },
  ],
})
