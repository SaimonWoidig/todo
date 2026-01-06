import type { CreateClientConfig } from "./gen/client"

export const createClientConfig: CreateClientConfig = (config) => ({
  ...config,
})
