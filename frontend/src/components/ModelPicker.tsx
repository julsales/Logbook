import {useEffect, useState} from 'react';
import {ListChatModelChoices, SelectedChatModel, SetSelectedChatModel} from '../../wailsjs/go/main/App';
import {modelPickerList, modelPickerOption, modelPickerOptionActive} from './classes';
import {CHAT_MODEL_EVENT, emitChatModelChange, type ChatModelChoice} from '../lib/chatModel';

function normalizeChoice(raw: unknown): ChatModelChoice | null {
  if (!raw || typeof raw !== 'object') return null;
  const rec = raw as Record<string, unknown>;
  const id = String(rec.id ?? rec.ID ?? '');
  if (!id) return null;
  return {
    id,
    compatible: Boolean(rec.compatible ?? rec.Compatible ?? false),
    recommended: Boolean(rec.recommended ?? rec.Recommended ?? false),
  };
}

function fitLabel(choice: ChatModelChoice): string {
  if (choice.recommended) return 'Recommended';
  if (choice.compatible) return 'Fits this machine';
  return 'May not fit';
}

export function ModelPicker() {
  const [modelID, setModelID] = useState('');
  const [choices, setChoices] = useState<ChatModelChoice[]>([]);

  useEffect(() => {
    let active = true;

    async function load() {
      try {
        const [selected, rawChoices] = await Promise.all([
          SelectedChatModel(),
          ListChatModelChoices(),
        ]);
        if (!active) return;
        setModelID(String(selected ?? ''));
        setChoices((rawChoices ?? []).map(normalizeChoice).filter((choice): choice is ChatModelChoice => choice !== null));
      } catch {
        if (active) {
          setModelID('');
          setChoices([]);
        }
      }
    }

    void load();
    function onChanged(event: Event) {
      const id = String((event as CustomEvent<string>).detail ?? '');
      if (id) setModelID(id);
    }
    window.addEventListener(CHAT_MODEL_EVENT, onChanged);
    return () => {
      active = false;
      window.removeEventListener(CHAT_MODEL_EVENT, onChanged);
    };
  }, []);

  async function choose(id: string) {
    try {
      await SetSelectedChatModel(id);
      setModelID(id);
      emitChatModelChange(id);
    } catch {
      // Keep the previous selection visible when persist fails.
    }
  }

  if (choices.length === 0) {
    return <p className="m-0 text-[0.8125rem] text-[var(--text-muted)]">No catalog models.</p>;
  }

  return (
    <div className={modelPickerList} role="radiogroup" aria-label="Chat model">
      {choices.map((choice) => {
        const selected = choice.id === modelID;
        return (
          <button
            className={`${modelPickerOption} ${selected ? modelPickerOptionActive : ''}`}
            type="button"
            role="radio"
            aria-checked={selected}
            key={choice.id}
            onClick={() => { void choose(choice.id); }}
          >
            <span className="font-semibold">{choice.id}</span>
            <span className="text-[0.6875rem] text-[var(--text-muted)]">{fitLabel(choice)}</span>
          </button>
        );
      })}
    </div>
  );
}
