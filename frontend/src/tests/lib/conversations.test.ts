import {describe, expect, it} from 'vitest';
import {groupByDate, normalizeConversations} from '../../lib/conversations';

const at = (id: number, date: Date) =>
  normalizeConversations([{id, title: `c${id}`, updatedAt: date.toISOString(), messageCount: 2}])[0];

describe('groupByDate', () => {
  // Local time, so the calendar day is the reader's.
  const now = new Date(2026, 11, 8, 0, 30);

  it('splits by calendar day, not by elapsed hours, keeping the list order', () => {
    const groups = groupByDate(
      [
        at(1, new Date(2026, 11, 8, 0, 10)),
        at(2, new Date(2026, 11, 7, 23, 50)),
        at(3, new Date(2026, 11, 6, 12, 0)),
        at(4, new Date(2026, 11, 1, 0, 5)),
        at(5, new Date(2026, 10, 30, 23, 0)),
      ],
      now,
    );

    expect(groups.map((group) => [group.key, group.items.map((item) => item.id)])).toEqual([
      ['today', [1]],
      ['yesterday', [2]],
      ['week', [3, 4]],
      ['older', [5]],
    ]);
  });

  it('leaves out empty groups and puts an unreadable date with the older ones', () => {
    const unknown = normalizeConversations([{id: 9, title: 'x', updatedAt: ''}]);

    expect(groupByDate(unknown, now).map((group) => group.key)).toEqual(['older']);
  });
});
