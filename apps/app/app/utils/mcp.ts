// SPDX-License-Identifier: Apache-2.0
import { apiBase } from '@my-wishes/api-client'

/**
 * The address an MCP client connects to. `apiUrl` is the API base from the settings, empty
 * when the API lives on the host of the app, below `/api`. `origin` is the origin of the page.
 */
export function mcpEndpoint(apiUrl: string, origin: string): string {
  return `${apiBase(apiUrl, origin)}/mcp`
}
