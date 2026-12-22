import { render } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { BarChart } from './BarChart';

describe('BarChart', () => {
  it('draws one rect per value', () => {
    const { container } = render(
      <BarChart
        ariaLabel="Births and deaths"
        groups={[
          { label: 't10', values: [{ label: 'births', color: '#35D07F', value: 3 }, { label: 'deaths', color: '#E35D6A', value: 1 }] },
          { label: 't20', values: [{ label: 'births', color: '#35D07F', value: 5 }, { label: 'deaths', color: '#E35D6A', value: 2 }] },
        ]}
      />,
    );
    expect(container.querySelectorAll('rect')).toHaveLength(4);
  });

  it('renders an empty chart without groups', () => {
    const { container } = render(<BarChart ariaLabel="Empty" groups={[]} />);
    expect(container.querySelectorAll('rect')).toHaveLength(0);
  });

  it('sizes taller bars for larger values', () => {
    const { container } = render(
      <BarChart ariaLabel="Sizes" groups={[{ label: 'g', values: [{ label: 'small', color: '#fff', value: 1 }, { label: 'big', color: '#fff', value: 10 }] }]} />,
    );
    const heights = [...container.querySelectorAll('rect')].map((r) => Number(r.getAttribute('height')));
    expect(heights[1]).toBeGreaterThan(heights[0]);
  });
});
