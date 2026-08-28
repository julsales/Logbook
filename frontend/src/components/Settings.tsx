import {generalChatColumn, generalChatPage} from './classes';
import {ModelPicker} from './ModelPicker';

type SettingsProps = {
  ollamaReady?: boolean;
};

export function Settings({ollamaReady = false}: SettingsProps) {
  return (
    <section className={generalChatPage} aria-label="Settings" data-testid="settings-page">
      <div className={generalChatColumn}>
        <div className="flex flex-col gap-1">
          <h1 className="m-0 text-[1.5rem] font-semibold text-[var(--text)]">Settings</h1>
          <p className="m-0 text-[0.8125rem] leading-snug text-[var(--text-secondary)]">
            Local AI preferences for this workspace.
          </p>
        </div>

        <section className="flex flex-col gap-3" aria-labelledby="settings-local-ai">
          <div className="flex flex-col gap-1">
            <h2 className="m-0 text-[1.125rem] font-semibold text-[var(--text)]" id="settings-local-ai">
              Local AI
            </h2>
            <p className="m-0 text-[0.8125rem] leading-snug text-[var(--text-secondary)]" role="status">
              {ollamaReady ? 'Ollama is ready.' : 'Ollama is not ready. Notes, flashcards, and the rest of Logbook still work.'}
            </p>
            <p className="m-0 text-[0.8125rem] leading-snug text-[var(--text-secondary)]">
              Pick an official Ollama chat model. The recommended row is the one that fits this machine and ranks highest for tool calling. Embeddings stay nomic-embed-text.
            </p>
          </div>
          <ModelPicker />
        </section>
      </div>
    </section>
  );
}
