import {Skeleton, TypingDots} from './ui/Skeleton';

type ChatGenerationStatusProps = {
  stopping: boolean;
  /** True until the first words of the reply arrive: the bubble holds a text placeholder. */
  waiting?: boolean;
  onStop: () => void;
};

/**
 * The bubble that stands in for a reply while it is being written: typing
 * dots, what is happening, and Stop. Only the status text is announced.
 */
export function ChatGenerationStatus({stopping, waiting = false, onStop}: ChatGenerationStatusProps) {
  return (
    <div className={`lb-m a gen${waiting ? ' wait' : ''}`} data-role="assistant" data-waiting={waiting || undefined}>
      <TypingDots />
      <p role="status">{stopping ? 'Stopping…' : 'Generating response…'}</p>
      <button className="lb-btn" type="button" aria-label="Stop generating" disabled={stopping} onClick={onStop}>
        Stop
      </button>
      {waiting ? <Skeleton lines={3} /> : null}
    </div>
  );
}
