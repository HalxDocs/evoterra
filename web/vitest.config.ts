import { defineConfig } from 'vitest/config';

// Component tests need a DOM; the few existing lib tests run fine there too.
export default defineConfig({
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.test.{ts,tsx}'],
  },
});
