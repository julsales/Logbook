import {dirname, resolve} from 'node:path';
import {fileURLToPath} from 'node:url';
import {createServer} from 'vite';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');

/** Serves the frontend source on a free local port; nothing is written to dist. */
export async function startServer() {
  const server = await createServer({
    root,
    logLevel: 'error',
    clearScreen: false,
    server: {host: '127.0.0.1', port: 0, strictPort: false, hmr: false, watch: null},
  });
  await server.listen();
  const address = server.httpServer?.address();
  if (!address || typeof address === 'string') throw new Error('The preview server did not start.');
  return {url: `http://127.0.0.1:${address.port}/`, close: () => server.close()};
}
