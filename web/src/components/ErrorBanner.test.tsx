import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { ErrorBanner } from './ErrorBanner';

describe('ErrorBanner', () => {
  it('renders nothing without a message', () => {
    const { container } = render(<ErrorBanner message={null} onDismiss={() => {}} />);
    expect(container).toBeEmptyDOMElement();
  });

  it('shows the message as an alert and dismisses on click', async () => {
    const onDismiss = vi.fn();
    render(<ErrorBanner message="invalid_config: width out of range" onDismiss={onDismiss} />);
    expect(screen.getByRole('alert')).toHaveTextContent('invalid_config: width out of range');
    await userEvent.click(screen.getByRole('button', { name: /dismiss/i }));
    expect(onDismiss).toHaveBeenCalledTimes(1);
  });
});
