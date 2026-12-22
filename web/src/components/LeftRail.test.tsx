import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { LeftRail } from './LeftRail';

describe('LeftRail', () => {
  it('renders every workspace destination', () => {
    render(<LeftRail screen="world" onNavigate={() => {}} />);
    for (const label of ['World Lab', 'Organisms', 'Analytics', 'Experiments', 'Settings']) {
      expect(screen.getByRole('button', { name: label })).toBeInTheDocument();
    }
  });

  it('marks the current screen with aria-current', () => {
    render(<LeftRail screen="analytics" onNavigate={() => {}} />);
    expect(screen.getByRole('button', { name: 'Analytics' })).toHaveAttribute('aria-current', 'page');
    expect(screen.getByRole('button', { name: 'World Lab' })).not.toHaveAttribute('aria-current');
  });

  it('navigates on click', async () => {
    const onNavigate = vi.fn();
    render(<LeftRail screen="world" onNavigate={onNavigate} />);
    await userEvent.click(screen.getByRole('button', { name: 'Experiments' }));
    expect(onNavigate).toHaveBeenCalledWith('experiments');
  });
});
