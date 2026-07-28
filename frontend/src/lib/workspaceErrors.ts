export const WORKSPACE_ERROR = {
  NOT_CONFIGURED: 'workspace is not configured',
  NOT_OPEN: 'workspace is not open',
  FILES_DIR_UNAVAILABLE: 'workspace files directory is unavailable',
} as const;

export type WorkspaceErrorCode = typeof WORKSPACE_ERROR[keyof typeof WORKSPACE_ERROR];

export function workspaceErrorCode(message: string): WorkspaceErrorCode | null {
  for (const code of Object.values(WORKSPACE_ERROR)) {
    if (message === code || message.startsWith(`${code}:`)) {
      return code;
    }
  }
  return null;
}

export function isFirstUseWorkspaceError(err: unknown): boolean {
  const message = errorMessage(err);
  const code = workspaceErrorCode(message);
  return code === WORKSPACE_ERROR.NOT_CONFIGURED || code === WORKSPACE_ERROR.NOT_OPEN;
}

function errorMessage(err: unknown): string {
  if (err instanceof Error && err.message.trim()) return err.message;
  if (typeof err === 'string' && err.trim()) return err;
  return '';
}
