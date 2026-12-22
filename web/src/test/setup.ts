// Shared test setup: jest-dom matchers + explicit RTL cleanup.
// Vitest globals are disabled (tests import describe/it), so Testing Library
// cannot register its own afterEach hook here.
import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';

afterEach(() => cleanup());

// jsdom does not implement ResizeObserver; components using useElementSize
// only need a no-op observer to render.
class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}
if (!('ResizeObserver' in globalThis)) {
  globalThis.ResizeObserver = ResizeObserverStub as unknown as typeof ResizeObserver;
}
