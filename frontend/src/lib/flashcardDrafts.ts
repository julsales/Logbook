/** One card suggested by the model, not saved yet. */
export type FlashcardDraft = {
  front: string;
  back: string;
};

// "Q: text", also when the model adds a list marker or bold around the label.
const LABELLED_LINE = /^\s*(?:[-*+]\s+|\d+[.)]\s+)?(?:\*\*)?\s*([QA])\s*[:.)]\s*(?:\*\*)?\s*(.*)$/i;

/**
 * Reads the cards out of a flashcard draft: a `Q:` line followed by an `A:`
 * line, each of which may run over the next lines. A question without an
 * answer, or the other way round, is left out.
 */
export function parseFlashcardDrafts(markdown: string): FlashcardDraft[] {
  const drafts: FlashcardDraft[] = [];
  let front: string[] = [];
  let back: string[] = [];
  let side: 'front' | 'back' | null = null;

  function flush() {
    const card = {front: front.join('\n').trim(), back: back.join('\n').trim()};
    if (card.front && card.back) drafts.push(card);
    front = [];
    back = [];
    side = null;
  }

  for (const line of markdown.replaceAll('\r\n', '\n').split('\n')) {
    const match = LABELLED_LINE.exec(line);
    if (match?.[1].toUpperCase() === 'Q') {
      flush();
      front = [match[2]];
      side = 'front';
    } else if (match && side !== null) {
      back.push(match[2]);
      side = 'back';
    } else if (!match && side === 'front') {
      front.push(line);
    } else if (!match && side === 'back') {
      back.push(line);
    }
  }
  flush();
  return drafts;
}
