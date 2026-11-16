import {chatBubbleAssistant, secondaryButton} from './classes';

export function ChatGenerationStatus({stopping, onStop}: {stopping: boolean; onStop: () => void}) {
  return (
    <div className={chatBubbleAssistant} data-role="assistant">
      <p className="m-0 text-[0.8125rem] text-[var(--text-secondary)]" role="status" aria-live="polite">
        {stopping ? 'Stopping…' : 'Generating response…'}
      </p>
      <button className={secondaryButton} type="button" aria-label="Stop generating" disabled={stopping} onClick={onStop}>
        Stop
      </button>
    </div>
  );
}
