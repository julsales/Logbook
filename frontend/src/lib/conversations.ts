/** A general-chat conversation as the history lists it. */
export type Conversation = {
  id: number;
  title: string;
  updatedAt: string;
  current: boolean;
  /** No message yet: there is nothing to rename or delete. */
  empty: boolean;
  /** The message text a search matched; empty when the title matched. */
  snippet: string;
};

export type DateGroup = {key: 'today' | 'yesterday' | 'week' | 'older'; items: Conversation[]};

export function normalizeConversations(raw: unknown): Conversation[] {
  if (!Array.isArray(raw)) return [];
  return raw.map((item) => {
    const record = item as Record<string, unknown>;
    return {
      id: Number(record.id ?? record.ID ?? 0),
      title: String(record.title ?? record.Title ?? ''),
      updatedAt: String(record.updatedAt ?? record.UpdatedAt ?? ''),
      current: Boolean(record.current ?? record.Current),
      empty: Number(record.messageCount ?? record.MessageCount ?? 1) === 0,
      snippet: String(record.snippet ?? record.Snippet ?? ''),
    };
  });
}

/** Calendar days from the date to now in local time; Infinity when unknown. */
export function daysSince(iso: string, now: Date): number {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return Infinity;
  const day = (value: Date) => Date.UTC(value.getFullYear(), value.getMonth(), value.getDate());
  return Math.round((day(now) - day(date)) / 86_400_000);
}

function groupKey(days: number): DateGroup['key'] {
  if (days <= 0) return 'today';
  if (days === 1) return 'yesterday';
  return days <= 7 ? 'week' : 'older';
}

/** Today, Yesterday, Last 7 days and Older, in that order, without the empty ones. */
export function groupByDate(conversations: Conversation[], now = new Date()): DateGroup[] {
  const groups: DateGroup[] = (['today', 'yesterday', 'week', 'older'] as const).map((key) => ({key, items: []}));
  for (const conversation of conversations) {
    const key = groupKey(daysSince(conversation.updatedAt, now));
    groups.find((group) => group.key === key)?.items.push(conversation);
  }
  return groups.filter((group) => group.items.length > 0);
}
