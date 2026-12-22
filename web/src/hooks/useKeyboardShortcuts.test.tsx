import { fireEvent, renderHook } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useKeyboardShortcuts } from './useKeyboardShortcuts';

function setup() {
  const onToggle = vi.fn();
  const onStep = vi.fn();
  const onEscape = vi.fn();
  renderHook(() => useKeyboardShortcuts({ onToggle, onStep, onEscape }));
  return { onToggle, onStep, onEscape };
}

describe('useKeyboardShortcuts', () => {
  it('maps space to toggle, s to step and escape to clear', () => {
    const { onToggle, onStep, onEscape } = setup();
    fireEvent.keyDown(window, { key: ' ' });
    fireEvent.keyDown(window, { key: 's' });
    fireEvent.keyDown(window, { key: 'Escape' });
    expect(onToggle).toHaveBeenCalledTimes(1);
    expect(onStep).toHaveBeenCalledTimes(1);
    expect(onEscape).toHaveBeenCalledTimes(1);
  });

  it('ignores shortcuts while typing in a field', () => {
    const { onToggle, onStep } = setup();
    const input = document.createElement('input');
    document.body.appendChild(input);
    fireEvent.keyDown(input, { key: ' ' });
    fireEvent.keyDown(input, { key: 's' });
    expect(onToggle).not.toHaveBeenCalled();
    expect(onStep).not.toHaveBeenCalled();
    input.remove();
  });

  it('ignores shortcuts with modifiers held', () => {
    const { onToggle } = setup();
    fireEvent.keyDown(window, { key: ' ', ctrlKey: true });
    fireEvent.keyDown(window, { key: ' ', metaKey: true });
    fireEvent.keyDown(window, { key: ' ', altKey: true });
    expect(onToggle).not.toHaveBeenCalled();
  });

  it('ignores unrelated keys', () => {
    const { onToggle, onStep, onEscape } = setup();
    fireEvent.keyDown(window, { key: 'x' });
    expect(onToggle).not.toHaveBeenCalled();
    expect(onStep).not.toHaveBeenCalled();
    expect(onEscape).not.toHaveBeenCalled();
  });
});
