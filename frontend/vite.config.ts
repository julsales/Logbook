import {defineConfig} from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  test: {
    environment: 'jsdom',
    // Stylesheets are empty in tests, except the ones a test reads as text.
    css: {include: [/styles\/(library|note|study|quiz|trash|ui)\.css/]},
  },
});
