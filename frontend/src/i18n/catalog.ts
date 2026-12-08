import type {Language} from './define';
import app from './messages/app';
import common from './messages/common';
import shell from './messages/shell';
import settings from './messages/settings';
import ai from './messages/ai';
import ml from './messages/ml';
import firstRun from './messages/firstRun';
import library from './messages/library';
import note from './messages/note';
import quiz from './messages/quiz';
import study from './messages/study';
import importing from './messages/importing';
import chat from './messages/chat';
import trash from './messages/trash';

/** Every area of the interface, each with its messages in both languages. */
export const areas = {
  app,
  common,
  shell,
  settings,
  ai,
  ml,
  firstRun,
  library,
  note,
  quiz,
  study,
  importing,
  chat,
  trash,
};

type Areas = typeof areas;

/** A message key such as `app.loading`: the area, a dot, the message name. */
export type MessageKey = {
  [Area in keyof Areas & string]: `${Area}.${keyof Areas[Area]['en'] & string}`;
}[keyof Areas & string];

export type Catalog = Record<Language, Record<string, string>>;

/** The messages of every language, keyed by `area.name`. */
export function buildCatalog(source: Record<string, {en: Record<string, string>; 'pt-BR': Record<string, string>}>) {
  const catalog: Catalog = {en: {}, 'pt-BR': {}};
  for (const [area, messages] of Object.entries(source)) {
    for (const language of Object.keys(catalog) as Language[]) {
      for (const [name, text] of Object.entries(messages[language])) catalog[language][`${area}.${name}`] = text;
    }
  }
  return catalog;
}

export const catalog = buildCatalog(areas);
