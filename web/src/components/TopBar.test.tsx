import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { TopBar } from './TopBar';
import { run } from '../test/fixtures';

describe('TopBar', () => {
  it('shows only the save indicator without a run', () => {
    render(<TopBar run={null} savedAt={null} />);
    expect(screen.getByText('EVOTERRA')).toBeInTheDocument();
    expect(screen.getByText('unsaved')).toBeInTheDocument();
    expect(screen.queryByText(/seed/i)).not.toBeInTheDocument();
  });

  it('shows the active run name, status, seed and save time', () => {
    render(<TopBar run={run({ name: 'Meadow-01', seed: 481029, status: 'running' })} savedAt="12:00:01" />);
    expect(screen.getByText('Meadow-01')).toBeInTheDocument();
    expect(screen.getByText(/running/i)).toBeInTheDocument();
    expect(screen.getByText('481029')).toBeInTheDocument();
    expect(screen.getByText('saved 12:00:01')).toBeInTheDocument();
    expect(screen.getByText(/running/i).closest('.status-pill')).toHaveClass('running');
  });

  it('reflects paused and created statuses distinctly', () => {
    const { rerender } = render(<TopBar run={run({ status: 'paused' })} savedAt={null} />);
    expect(screen.getByText(/paused/i).closest('.status-pill')).toHaveClass('paused');
    rerender(<TopBar run={run({ status: 'created' })} savedAt={null} />);
    expect(screen.getByText(/created/i).closest('.status-pill')).toHaveClass('created');
  });
});
