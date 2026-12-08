import {useEffect, useLayoutEffect, useRef} from 'react';
import type {TextareaHTMLAttributes} from 'react';

type LineFieldProps = Omit<TextareaHTMLAttributes<HTMLTextAreaElement>, 'onChange' | 'rows' | 'value'> & {
  value: string;
  onChange: (value: string) => void;
};

/** Makes the field as tall as its lines. */
function fit(field: HTMLTextAreaElement | null) {
  if (!field) return;
  field.style.height = 'auto';
  field.style.height = `${field.scrollHeight + field.offsetHeight - field.clientHeight}px`;
}

/**
 * A field for one line of text that wraps and grows when the text does not
 * fit, so it is never cut off. Enter does not start a new line: it submits
 * the form the field is in, as it does in a text input.
 */
export function LineField({value, onChange, onKeyDown, className, ...rest}: LineFieldProps) {
  const ref = useRef<HTMLTextAreaElement>(null);

  useLayoutEffect(() => fit(ref.current), [value]);

  // The same text takes more lines when the field gets narrower.
  useEffect(() => {
    const field = ref.current;
    if (!field || typeof ResizeObserver === 'undefined') return;
    let width = field.clientWidth;
    const observer = new ResizeObserver(() => {
      if (field.clientWidth === width) return;
      width = field.clientWidth;
      fit(field);
    });
    observer.observe(field);
    return () => observer.disconnect();
  }, []);

  return (
    <textarea
      {...rest}
      ref={ref}
      className={className ? `${className} lb-line` : 'lb-line'}
      rows={1}
      value={value}
      onChange={(event) => onChange(event.target.value.replace(/\s*[\r\n]+\s*/g, ' '))}
      onKeyDown={(event) => {
        onKeyDown?.(event);
        if (event.key !== 'Enter' || event.nativeEvent.isComposing) return;
        event.preventDefault();
        event.currentTarget.form?.requestSubmit();
      }}
    />
  );
}
