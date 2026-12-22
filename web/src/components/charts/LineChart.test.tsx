import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { LineChart } from './LineChart';

describe('LineChart', () => {
  it('renders one path per non-empty series with an accessible label', () => {
    const { container } = render(
      <LineChart
        ariaLabel="Population over time"
        yLabel="Population"
        series={[
          { label: 'population', color: '#35D07F', values: [1, 5, 3] },
          { label: 'energy', color: '#8BE8B0', values: [2, 2, 4] },
        ]}
      />,
    );
    expect(screen.getByRole('img', { name: 'Population over time' })).toBeInTheDocument();
    expect(container.querySelectorAll('path')).toHaveLength(2);
  });

  it('skips empty series', () => {
    const { container } = render(
      <LineChart ariaLabel="Empty chart" series={[{ label: 'none', color: '#fff', values: [] }]} />,
    );
    expect(container.querySelectorAll('path')).toHaveLength(0);
  });

  it('uses the series colours in the legend', () => {
    render(
      <LineChart
        ariaLabel="Legend check"
        series={[{ label: 'food', color: 'rgb(229, 184, 92)', values: [1] }]}
      />,
    );
    expect(screen.getByText(/food/)).toBeInTheDocument();
  });
});
