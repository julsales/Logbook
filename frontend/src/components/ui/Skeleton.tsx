import type {CSSProperties, ReactNode} from 'react';

/** Line lengths that read as a paragraph: full lines, then a short last one. */
const LINE_WIDTHS = ['100%', '92%', '96%', '84%'];
const LAST_LINE_WIDTH = '60%';

type SkeletonProps = {
  /** How many lines of text the placeholder stands for. */
  lines?: number;
  /** A taller first bar, where a title will be. */
  title?: boolean;
  /** Bars that sit on the rules of a sheet, one per ruled line. */
  ruled?: boolean;
  className?: string;
};

/**
 * Bars shaped like lines of text, for text that is on its way. It is
 * decoration: wrap it in `Loading` (or put a status beside it) so a screen
 * reader hears what is loading instead of the bars.
 */
export function Skeleton({lines = 3, title = false, ruled = false, className = ''}: SkeletonProps) {
  return (
    <span className={`lb-sk${ruled ? ' ruled' : ''}${className ? ` ${className}` : ''}`} aria-hidden="true">
      {title ? <span className="lb-skl t" /> : null}
      {Array.from({length: lines}, (_, index) => (
        <span className="lb-skl" key={index} style={{width: lineWidth(index, lines)}} />
      ))}
    </span>
  );
}

function lineWidth(index: number, lines: number): string {
  if (lines > 1 && index === lines - 1) return LAST_LINE_WIDTH;
  return LINE_WIDTHS[index % LINE_WIDTHS.length];
}

type SkeletonRowsProps = {
  rows?: number;
  /** A second, shorter bar under each row, for a list with supporting text. */
  detail?: boolean;
  className?: string;
};

/** Rows of a list that is loading: a mark and a line of text each. */
export function SkeletonRows({rows = 4, detail = false, className = ''}: SkeletonRowsProps) {
  return (
    <span className={`lb-skrs${className ? ` ${className}` : ''}`} aria-hidden="true">
      {Array.from({length: rows}, (_, index) => (
        <span className="lb-skr" key={index}>
          <span className="lb-skl m" />
          <span className="lb-skrt">
            <span className="lb-skl" style={{width: ROW_WIDTHS[index % ROW_WIDTHS.length]}} />
            {detail ? <span className="lb-skl" style={{width: '36%'}} /> : null}
          </span>
        </span>
      ))}
    </span>
  );
}

const ROW_WIDTHS = ['72%', '54%', '64%', '46%'];

type LoadingProps = {
  /** What is loading, said once to a screen reader. */
  label: string;
  className?: string;
  style?: CSSProperties;
  children: ReactNode;
};

/** A loading region: its label is announced once, the placeholder is not read. */
export function Loading({label, className = '', style, children}: LoadingProps) {
  return (
    <div className={`lb-load${className ? ` ${className}` : ''}`} role="status" style={style}>
      <span className="lb-vh">{label}</span>
      {children}
    </div>
  );
}

/** Three dots for "the model is writing". Decoration: the status text says it. */
export function TypingDots() {
  return (
    <span className="lb-dots" aria-hidden="true">
      <i />
      <i />
      <i />
    </span>
  );
}
