import {describe, expect, it} from 'vitest';
import {
  alternativeForKey,
  emptyItemDraft,
  itemInput,
  itemTypeLabel,
  normalizeAttemptStart,
  normalizeQuizDraft,
  quizCountsLabel,
  splitBlank,
  validateItemDraft,
} from '../../lib/quiz';
import type {QuizItemDraft, QuizSummary} from '../../lib/quiz';

function multipleChoice(patch: Partial<QuizItemDraft> = {}): QuizItemDraft {
  return {
    type: 'multiple_choice',
    prompt: 'Where does glycolysis happen?',
    alternatives: [
      {text: 'In the cytoplasm', correct: true},
      {text: 'In the matrix', correct: false},
    ],
    answer: '',
    explanation: '',
    ...patch,
  };
}

describe('validateItemDraft', () => {
  it('accepts a multiple-choice question with one correct alternative', () => {
    expect(validateItemDraft(multipleChoice())).toEqual({});
  });

  it('asks for the question, the alternatives and the correct one on an empty form', () => {
    expect(validateItemDraft(emptyItemDraft())).toEqual({
      prompt: 'Write the question.',
      alternatives: 'Fill in every alternative, or remove the empty ones.',
      correct: 'Mark exactly one alternative as correct.',
    });
  });

  it('rejects fewer than 2 or more than 5 alternatives', () => {
    const one = multipleChoice({alternatives: [{text: 'Only', correct: true}]});
    const six = multipleChoice({
      alternatives: ['a', 'b', 'c', 'd', 'e', 'f'].map((text, index) => ({text, correct: index === 0})),
    });
    expect(validateItemDraft(one).alternatives).toBe('Use 2 to 5 alternatives.');
    expect(validateItemDraft(six).alternatives).toBe('Use 2 to 5 alternatives.');
  });

  it('rejects two correct alternatives and alternatives that repeat', () => {
    const twoCorrect = multipleChoice({
      alternatives: [
        {text: 'One', correct: true},
        {text: 'Two', correct: true},
      ],
    });
    const repeated = multipleChoice({
      alternatives: [
        {text: 'In the  Cytoplasm', correct: true},
        {text: 'in the cytoplasm', correct: false},
      ],
    });
    expect(validateItemDraft(twoCorrect).correct).toBe('Mark exactly one alternative as correct.');
    expect(validateItemDraft(repeated).alternatives).toBe('Two alternatives say the same thing.');
  });

  it('asks a typed question for its answer and ignores the alternatives', () => {
    const typed = {...emptyItemDraft('typed'), prompt: 'What is ATP?'};
    expect(validateItemDraft(typed)).toEqual({answer: 'Write the answer.'});
    expect(validateItemDraft({...typed, answer: 'Energy'})).toEqual({});
  });

  it('saves a typed question without alternatives and a multiple-choice one without a typed answer', () => {
    expect(itemInput({...emptyItemDraft('typed'), prompt: ' Q ', answer: ' A '})).toEqual({
      type: 'typed',
      prompt: 'Q',
      alternatives: [],
      answer: 'A',
      explanation: '',
    });
    expect(itemInput(multipleChoice({answer: 'left over'})).answer).toBe('');
  });
});

describe('what a quiz shows before it is answered', () => {
  it('drops the answers a one-step start sends along', () => {
    const started = normalizeAttemptStart({
      attempt: {id: 4, quizId: 9},
      questions: [
        {id: 1, type: 'typed', prompt: 'What is ATP?', answer: 'Energy', explanation: 'Because.', alternatives: []},
        {
          id: 2,
          type: 'multiple_choice',
          prompt: 'Pick one',
          answer: 'Right',
          alternatives: [
            {text: 'Right', correct: true},
            {text: 'Wrong', correct: false},
          ],
        },
      ],
    });
    expect(started).toEqual({
      attemptId: 4,
      quizId: 9,
      questions: [
        {id: 1, type: 'typed', prompt: 'What is ATP?', alternatives: [], area: undefined},
        {id: 2, type: 'multiple_choice', prompt: 'Pick one', alternatives: ['Right', 'Wrong'], area: undefined},
      ],
    });
    expect(JSON.stringify(started)).not.toMatch(/Energy|Because|correct/);
  });

  it('is nothing when no attempt or no question came back', () => {
    expect(normalizeAttemptStart(null)).toBeNull();
    expect(normalizeAttemptStart({attempt: {id: 1}, questions: []})).toBeNull();
  });

  it('keeps only questions, types and alternative texts of a draft', () => {
    const draft = normalizeQuizDraft({
      quizId: 3,
      noteId: 1,
      title: 'Cells',
      kind: 'enem',
      items: [
        {id: 11, type: 'multiple_choice', prompt: 'Pick', alternatives: ['A', 'B'], answer: 'A', explanation: 'x'},
      ],
    });
    expect(draft.items).toEqual([
      {id: 11, type: 'multiple_choice', prompt: 'Pick', alternatives: ['A', 'B'], area: undefined, origin: undefined},
    ]);
  });
});

describe('quiz helpers', () => {
  it('maps 1 to 5 and A to E to an alternative that exists', () => {
    expect(alternativeForKey('1', 4)).toBe(0);
    expect(alternativeForKey('d', 4)).toBe(3);
    expect(alternativeForKey('D', 4)).toBe(3);
    expect(alternativeForKey('5', 4)).toBe(-1);
    expect(alternativeForKey('e', 4)).toBe(-1);
    expect(alternativeForKey('Enter', 4)).toBe(-1);
  });

  it('splits a fill-in-the-blank sentence around its blank', () => {
    expect(splitBlank('Fill in the missing word: The Krebs cycle happens in the ____ of the mitochondria.')).toEqual({
      before: 'The Krebs cycle happens in the ',
      after: ' of the mitochondria.',
    });
    expect(itemTypeLabel('typed', 'In the ____.')).toBe('Fill the blank');
    expect(itemTypeLabel('typed', 'What is ATP?')).toBe('Typed answer');
  });

  it('counts the questions of a quiz by type', () => {
    const quiz = {itemCount: 5, multipleChoiceCount: 3, typedCount: 2} as QuizSummary;
    expect(quizCountsLabel(quiz)).toBe('5 questions: 3 multiple choice, 2 typed');
    expect(quizCountsLabel({...quiz, itemCount: 1, multipleChoiceCount: 0, typedCount: 1})).toBe('1 typed question');
    expect(quizCountsLabel({...quiz, itemCount: 0})).toBe('No questions yet');
  });
});
