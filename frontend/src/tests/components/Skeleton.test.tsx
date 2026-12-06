import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen} from '@testing-library/react';
import {afterEach, describe, expect, it} from 'vitest';
import {Loading, Skeleton, SkeletonRows, TypingDots} from '../../components/ui/Skeleton';

afterEach(cleanup);

describe('Skeleton', () => {
  it('draws one bar per line of text, with a shorter last line, hidden from a screen reader', () => {
    const {container} = render(<Skeleton lines={3} />);

    const block = container.querySelector('.lb-sk');
    expect(block).toHaveAttribute('aria-hidden', 'true');
    const bars = block?.querySelectorAll('.lb-skl') ?? [];
    expect(bars).toHaveLength(3);
    expect((bars[0] as HTMLElement).style.width).toBe('100%');
    expect((bars[2] as HTMLElement).style.width).toBe('60%');
  });

  it('adds a title bar when asked', () => {
    const {container} = render(<Skeleton title lines={2} />);

    expect(container.querySelectorAll('.lb-skl')).toHaveLength(3);
    expect(container.querySelectorAll('.lb-skl.t')).toHaveLength(1);
  });

  it('draws list rows with a mark and a line each', () => {
    const {container} = render(<SkeletonRows rows={4} />);

    expect(container.querySelector('.lb-skrs')).toHaveAttribute('aria-hidden', 'true');
    expect(container.querySelectorAll('.lb-skr')).toHaveLength(4);
    expect(container.querySelectorAll('.lb-skl.m')).toHaveLength(4);
  });
});

describe('Loading', () => {
  it('says what is loading once, as a status, and does not read the bars', () => {
    render(
      <Loading label="Opening note…">
        <Skeleton lines={4} />
      </Loading>,
    );

    const status = screen.getByRole('status');
    expect(status).toHaveTextContent('Opening note…');
    expect(screen.getAllByRole('status')).toHaveLength(1);
    expect(status.querySelector('.lb-sk')).toHaveAttribute('aria-hidden', 'true');
  });
});

describe('TypingDots', () => {
  it('is three dots that a screen reader skips', () => {
    const {container} = render(<TypingDots />);

    const dots = container.querySelector('.lb-dots');
    expect(dots).toHaveAttribute('aria-hidden', 'true');
    expect(dots?.children).toHaveLength(3);
  });
});
