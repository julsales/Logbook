export const WORKSPACE_OPENED_EVENT = 'logbook:workspace-opened';

// Anything that reads workspace-scoped settings at mount time (the chat model
// chip, for example) can boot before the workspace is open and would otherwise
// keep showing the pre-workspace fallback.
export function emitWorkspaceOpened() {
  window.dispatchEvent(new CustomEvent(WORKSPACE_OPENED_EVENT));
}
