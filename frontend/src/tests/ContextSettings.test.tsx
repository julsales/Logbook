import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, expect, it, vi} from 'vitest';
import {ContextSettings} from '../components/ContextSettings';

const api = vi.hoisted(() => ({get: vi.fn(), save: vi.fn()}));
vi.mock('../../wailsjs/go/main/App', () => ({GetAIContext: api.get, SetAIContext: api.save}));
const options = [8192, 16384, 32768, 65536];
beforeEach(() => {
  api.get.mockReset().mockResolvedValue({selected: 0, resolved: 16384, model: 'llama3.2:3b', options});
  api.save.mockReset().mockResolvedValue(undefined);
});
afterEach(cleanup);

it('shows Auto with the window the model gets and saves a fixed size', async () => {
  const user = userEvent.setup();
  render(<ContextSettings />);
  const select = await screen.findByLabelText('Context size');
  await waitFor(() => expect(select).toBeEnabled());
  expect(select).toHaveValue('0');
  expect(screen.getByText('llama3.2:3b uses 16k tokens.')).toBeInTheDocument();

  api.get.mockResolvedValue({selected: 32768, resolved: 32768, model: 'llama3.2:3b', options});
  await user.selectOptions(select, '32768');

  expect(api.save).toHaveBeenCalledExactlyOnceWith(32768);
  await waitFor(() => expect(screen.getByText('llama3.2:3b uses 32k tokens.')).toBeInTheDocument());
});

it('keeps the saved value when saving fails', async () => {
  api.save.mockRejectedValueOnce(new Error('Database unavailable'));
  const user = userEvent.setup();
  render(<ContextSettings />);
  const select = await screen.findByLabelText('Context size');
  await waitFor(() => expect(select).toBeEnabled());
  await user.selectOptions(select, '8192');
  expect(await screen.findByRole('alert')).toHaveTextContent('Could not save');
  expect(select).toHaveValue('0');
});
