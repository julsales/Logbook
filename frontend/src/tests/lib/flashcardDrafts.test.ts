import {describe, expect, it} from 'vitest';
import {parseFlashcardDrafts} from '../../lib/flashcardDrafts';

describe('parseFlashcardDrafts', () => {
  it('reads each Q and A pair as one card', () => {
    expect(parseFlashcardDrafts('Q: What is ATP?\nA: Energy currency.\n\nQ: Where?\nA: Mitochondria.')).toEqual([
      {front: 'What is ATP?', back: 'Energy currency.'},
      {front: 'Where?', back: 'Mitochondria.'},
    ]);
  });

  it('keeps the lines that continue a question or an answer', () => {
    expect(parseFlashcardDrafts('Q: List the stages\nof respiration\nA: Glycolysis\nKrebs cycle')).toEqual([
      {front: 'List the stages\nof respiration', back: 'Glycolysis\nKrebs cycle'},
    ]);
  });

  it('accepts list markers, bold labels, lower case and Windows line ends', () => {
    expect(parseFlashcardDrafts('1. **Q:** One?\r\n   **A:** First.\r\n- q: Two?\r\n- a: Second.')).toEqual([
      {front: 'One?', back: 'First.'},
      {front: 'Two?', back: 'Second.'},
    ]);
  });

  it('leaves out a question without an answer and an answer without a question', () => {
    expect(parseFlashcardDrafts('A: Orphan answer\nQ: No answer here\nQ: Complete?\nA: Yes.\nQ: Trailing')).toEqual([
      {front: 'Complete?', back: 'Yes.'},
    ]);
  });

  it('returns nothing for text that is not cards', () => {
    expect(parseFlashcardDrafts('Here are some ideas to study.')).toEqual([]);
    expect(parseFlashcardDrafts('')).toEqual([]);
  });
});
