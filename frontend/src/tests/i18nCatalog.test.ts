import {describe, expect, it, vi} from 'vitest';
import {areas, buildCatalog, catalog} from '../i18n/catalog';
import {dateLocale, fileStatusLabel, getLanguage, languageOfLocale, resolveLanguage, setLanguage, t} from '../i18n';
import type {MessageKey} from '../i18n';
import {languageFitLabel, modelSummary} from '../lib/chatModel';

/** Words that are the same in English and Brazilian Portuguese (names, units, loanwords). */
const SAME_IN_BOTH = new Set([
  'common.colorCoral',
  'common.colorKraft',
  'shell.chat',
  'settings.logs',
  'ai.contextTokens',
  'ml.enemArea',
  'firstRun.sourcePdf',
  'firstRun.memorySize',
  'library.flashcards',
  'library.sourceMarkdown',
  'library.sourceTxt',
  'library.sourcePdf',
  'study.tabEnem',
  'note.tabFlashcards',
  'note.tabQuiz',
  'note.tagWord',
  'note.flashcardsTitle',
  'quiz.title',
  'quiz.quizzes',
  'quiz.quizFallback',
  'quiz.quizHeading',
  'importing.sourcePdf',
  'chat.chat',
  'chat.modeChat',
  'chat.flashcards',
  'chat.tabChat',
]);

const placeholders = (text: string) => [...new Set(text.match(/\{\w+\}/g) ?? [])].sort();

describe('the message catalog', () => {
  const english = catalog.en;
  const portuguese = catalog['pt-BR'];

  it('has the same keys in English and Brazilian Portuguese', () => {
    expect(Object.keys(portuguese).sort()).toEqual(Object.keys(english).sort());
  });

  it('has no empty message in either language', () => {
    for (const language of [english, portuguese]) {
      for (const [key, text] of Object.entries(language)) {
        expect(text.trim(), key).not.toBe('');
      }
    }
  });

  it('uses the same placeholders in both languages', () => {
    for (const key of Object.keys(english)) {
      expect(placeholders(portuguese[key]), key).toEqual(placeholders(english[key]));
    }
  });

  it('has the same plural forms in both languages', () => {
    for (const key of Object.keys(english)) {
      const forms = (text: string) => text.split('|').map((form) => placeholders(form));
      expect(forms(portuguese[key]), key).toEqual(forms(english[key]));
    }
  });

  it('does not leave an English message untranslated', () => {
    const untranslated = Object.keys(english).filter(
      (key) => english[key] === portuguese[key] && !SAME_IN_BOTH.has(key),
    );
    expect(untranslated).toEqual([]);
  });

  it('names every area of the interface', () => {
    expect(Object.keys(areas).length).toBeGreaterThan(5);
    for (const [area, messages] of Object.entries(areas)) {
      expect(Object.keys(messages.en).length, area).toBeGreaterThan(0);
    }
  });

  it('notices a key that one language is missing', () => {
    const broken = buildCatalog({demo: {en: {a: 'A', b: 'B'}, 'pt-BR': {a: 'A'}}});
    expect(Object.keys(broken['pt-BR'])).not.toEqual(Object.keys(broken.en));
  });
});

describe('translating', () => {
  function inLanguage<T>(language: 'en' | 'pt-BR', run: () => T): T {
    const before = getLanguage();
    setLanguage(language);
    try {
      return run();
    } finally {
      setLanguage(before);
    }
  }

  it('follows the language of the app and fills placeholders', () => {
    expect(inLanguage('en', () => t('shell.closeTab', {title: 'Cells'}))).toBe('Close Cells');
    expect(inLanguage('pt-BR', () => t('shell.closeTab', {title: 'Células'}))).toBe('Fechar Células');
  });

  it('picks the singular for one and the plural otherwise', () => {
    expect(inLanguage('en', () => t('common.note', {count: 1}))).toBe('1 note');
    expect(inLanguage('en', () => t('common.note', {count: 3}))).toBe('3 notes');
    expect(inLanguage('pt-BR', () => t('common.note', {count: 1}))).toBe('1 nota');
    expect(inLanguage('pt-BR', () => t('common.note', {count: 0}))).toBe('0 notas');
  });

  it('keeps a placeholder it was not given', () => {
    expect(inLanguage('en', () => t('shell.closeTab'))).toBe('Close {title}');
  });

  it('falls back to English, then to the key, for a message the language lacks', () => {
    const language = catalog['pt-BR'];
    const saved = language['shell.today'];
    delete language['shell.today'];
    try {
      expect(inLanguage('pt-BR', () => t('shell.today'))).toBe('Today');
    } finally {
      language['shell.today'] = saved;
    }
    expect(inLanguage('en', () => t('nope.missing' as MessageKey))).toBe('nope.missing');
  });

  it('names the language on the page for assistive technology', () => {
    inLanguage('pt-BR', () => expect(document.documentElement.lang).toBe('pt-BR'));
    inLanguage('en', () => expect(document.documentElement.lang).toBe('en'));
  });

  it('formats dates for the language of the app', () => {
    expect(inLanguage('pt-BR', dateLocale)).toBe('pt-BR');
    expect(inLanguage('en', dateLocale)).toBe('en-GB');
  });

  it('says a file status in words, and shows one it does not know as it is', () => {
    expect(inLanguage('en', () => fileStatusLabel('unreadable'))).toBe('unreadable');
    expect(inLanguage('pt-BR', () => fileStatusLabel('unreadable'))).toBe('ilegível');
    expect(inLanguage('pt-BR', () => fileStatusLabel('changed_on_disk'))).toBe('changed on disk');
  });
});

describe('Auto, the default interface language', () => {
  it('reads any Portuguese locale as Brazilian Portuguese and everything else as English', () => {
    for (const locale of ['pt-BR', 'pt_BR.UTF-8', 'pt-PT', 'pt', 'PT-br'])
      expect(languageOfLocale(locale)).toBe('pt-BR');
    for (const locale of ['en-US', 'de-DE', 'es', 'ptolemy', '', undefined, null])
      expect(languageOfLocale(locale)).toBe('en');
  });

  it('follows the language the computer reports', () => {
    expect(resolveLanguage('auto', 'pt-BR')).toBe('pt-BR');
    expect(resolveLanguage('auto', 'en')).toBe('en');
    expect(resolveLanguage('', 'pt-BR')).toBe('pt-BR');
  });

  it('uses the window language when the computer does not say, and English when that is not known either', () => {
    const language = vi.spyOn(window.navigator, 'language', 'get');
    language.mockReturnValue('pt-BR');
    expect(resolveLanguage('auto', '')).toBe('pt-BR');
    language.mockReturnValue('fr-FR');
    expect(resolveLanguage('auto', '')).toBe('en');
    language.mockRestore();
  });

  it('keeps a language the person picked, whatever the computer says', () => {
    expect(resolveLanguage('en', 'pt-BR')).toBe('en');
    expect(resolveLanguage('pt-BR', 'en')).toBe('pt-BR');
  });
});

describe('what the app sends in English', () => {
  function inPortuguese<T>(run: () => T): T {
    setLanguage('pt-BR');
    try {
      return run();
    } finally {
      setLanguage('en');
    }
  }

  it('says a model of the catalog in the language of the app, and a model it does not know as it came', () => {
    expect(modelSummary('qwen3:8b', 'Balanced study companion')).toBe('Balanced study companion');
    expect(inPortuguese(() => modelSummary('qwen3:8b', 'Balanced study companion'))).toBe(
      'Companheiro de estudo equilibrado',
    );
    expect(inPortuguese(() => modelSummary('nomic-embed-text', 'Indexes notes so chat can search them'))).toBe(
      'Indexa as notas para o chat poder buscar nelas',
    );
    expect(inPortuguese(() => modelSummary('my-own:1b', 'A model of mine'))).toBe('A model of mine');
  });

  it('says the language support of a model in the language of the app', () => {
    expect(languageFitLabel('Portuguese: documented support')).toBe('Portuguese: documented support');
    expect(inPortuguese(() => languageFitLabel('Portuguese: documented support'))).toBe(
      'Português: suporte documentado',
    );
    expect(inPortuguese(() => languageFitLabel('Japanese: support not documented'))).toBe(
      'Japonês: suporte não documentado',
    );
    expect(inPortuguese(() => languageFitLabel('Klingon: documented support'))).toBe('Klingon: documented support');
  });
});
