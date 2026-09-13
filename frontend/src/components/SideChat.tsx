import {
  aiMarkdownBox,
  aiPanelActions,
  chatBubbleAssistant,
  chatBubbleUser,
  chatInputRow,
  chatMessages,
  chatModeRow,
  primaryButton,
  secondaryButton,
  studyTabActive,
  studyTabBase,
} from './classes';
import {MarkdownView} from './MarkdownView';
import {ACTION_DRAFT, type ChatMode} from './sideChatModel';
import type {QuizStart} from './types';
import {useSideChat} from './useSideChat';

type SideChatProps = {
  noteId: number;
  open: boolean;
  ollamaReady: boolean;
  selection?: string;
  noteBody?: string;
  onQuizStarted?: (quiz: QuizStart) => void;
};

const modeLabels: Record<ChatMode, string> = {
  ask: 'Ask',
  explain: 'Explain',
  socratic: 'Socratic',
};

export function SideChat({noteId, open, ollamaReady, selection = '', noteBody = '', onQuizStarted}: SideChatProps) {
  const chat = useSideChat({noteId, open, ollamaReady, selection, noteBody, onQuizStarted});

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3">
      {!ollamaReady ? (
        <p className="m-0 text-[0.8125rem] leading-snug text-[var(--text-secondary)]">
          Local AI is not ready. Notes, flashcards, and the rest of Logbook still work.
        </p>
      ) : null}

      {chat.errorText ? (
        <p className="m-0 text-[0.8125rem] text-[var(--danger)]" role="alert">{chat.errorText}</p>
      ) : null}

      <div className={chatModeRow} role="group" aria-label="Chat mode">
        {(Object.keys(modeLabels) as ChatMode[]).map((chatMode) => (
          <button
            key={chatMode}
            className={`${studyTabBase} ${chat.mode === chatMode ? studyTabActive : ''}`}
            type="button"
            aria-pressed={chat.mode === chatMode}
            disabled={!ollamaReady}
            onClick={() => chat.setMode(chatMode)}
          >
            {modeLabels[chatMode]}
          </button>
        ))}
      </div>

      <div className={chatMessages} aria-label="Chat messages">
        {chat.messages.length === 0 ? (
          <p className="m-0 text-[0.8125rem] italic text-[var(--text-muted)]">
            Ask a question about the note you're reading.
          </p>
        ) : (
          chat.messages.map((message) => (
            <div
              key={message.id}
              className={message.role === 'user' ? chatBubbleUser : chatBubbleAssistant}
              data-role={message.role}
            >
              {message.role === 'assistant' ? (
                <MarkdownView markdown={message.body} />
              ) : (
                message.body
              )}
            </div>
          ))
        )}
      </div>

      <section aria-label="Chat study actions">
        {chat.selectionMessage ? (
          <p className="m-0 mb-2 text-[0.8125rem] text-[var(--text-secondary)]">{chat.selectionMessage}</p>
        ) : null}
        <div className={aiPanelActions}>
          <button className={secondaryButton} type="button" disabled={chat.actionDisabled} onClick={() => { void chat.summarizeSelection(); }}>
            Summarize selection
          </button>
          <button className={secondaryButton} type="button" disabled={chat.actionDisabled} onClick={() => { void chat.explainSelection(); }}>
            Explain selection
          </button>
          <button className={secondaryButton} type="button" disabled={chat.actionDisabled} onClick={() => { void chat.draftFlashcards(); }}>
            Draft flashcards
          </button>
          <button className={secondaryButton} type="button" disabled={chat.actionDisabled} onClick={() => { void chat.startQuiz(); }}>
            Start quiz
          </button>
        </div>
        {chat.proposal ? (
          <div className="mt-3 flex flex-col gap-2">
            <div className={aiMarkdownBox}>
              <MarkdownView markdown={chat.proposal.markdown} />
            </div>
            <div className={aiPanelActions}>
              {chat.proposal.kind === ACTION_DRAFT ? (
                <button className={primaryButton} type="button" disabled={chat.actionBusy} onClick={() => { void chat.handleConfirmFlashcards(); }}>
                  Confirm
                </button>
              ) : null}
              <button className={secondaryButton} type="button" onClick={() => chat.setProposal(null)}>
                Dismiss
              </button>
            </div>
          </div>
        ) : null}
      </section>

      <div className={chatInputRow}>
        <input
          className="min-w-[160px] flex-1 rounded-[6px] border border-[var(--border)] bg-[var(--elevated)] px-3 py-2 text-[0.8125rem] text-[var(--text)] outline-none placeholder:text-[var(--text-muted)] focus:border-[var(--warning)]"
          type="text"
          placeholder="Ask about this note…"
          aria-label="Chat message"
          value={chat.input}
          disabled={!ollamaReady}
          onChange={(event) => chat.setInput(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === 'Enter') {
              event.preventDefault();
              void chat.handleSend();
            }
          }}
        />
        <button className={primaryButton} type="button" disabled={chat.sendDisabled} onClick={() => { void chat.handleSend(); }}>
          Send
        </button>
      </div>
    </div>
  );
}
