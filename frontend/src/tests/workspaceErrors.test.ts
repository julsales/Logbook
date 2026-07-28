import {describe, expect, it} from 'vitest';
import {WORKSPACE_ERROR, isFirstUseWorkspaceError, workspaceErrorCode} from '../lib/workspaceErrors';

describe('workspaceErrors', () => {
  it('recognizes stable workspace error codes with preserved causes', () => {
    expect(workspaceErrorCode(WORKSPACE_ERROR.NOT_CONFIGURED)).toBe(WORKSPACE_ERROR.NOT_CONFIGURED);
    expect(workspaceErrorCode(`${WORKSPACE_ERROR.FILES_DIR_UNAVAILABLE}: Access is denied.`)).toBe(WORKSPACE_ERROR.FILES_DIR_UNAVAILABLE);
  });

  it('treats only first-use codes as onboarding candidates', () => {
    expect(isFirstUseWorkspaceError(new Error(WORKSPACE_ERROR.NOT_CONFIGURED))).toBe(true);
    expect(isFirstUseWorkspaceError(new Error(WORKSPACE_ERROR.NOT_OPEN))).toBe(true);
    expect(isFirstUseWorkspaceError(new Error(`${WORKSPACE_ERROR.FILES_DIR_UNAVAILABLE}: Access is denied.`))).toBe(false);
  });
});
