/** The bubble that stands in for a reply while it is being written. */
export function ChatGenerationStatus({stopping, onStop}: {stopping: boolean; onStop: () => void}) {
  return (
    <div className="lb-m a gen" data-role="assistant">
      <p role="status" aria-live="polite">
        {stopping ? 'Stopping…' : 'Generating response…'}
      </p>
      <button className="lb-btn" type="button" aria-label="Stop generating" disabled={stopping} onClick={onStop}>
        Stop
      </button>
    </div>
  );
}
