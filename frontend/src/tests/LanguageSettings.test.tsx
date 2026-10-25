import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, expect, it, vi} from 'vitest';
import {LanguageSettings} from '../components/LanguageSettings';
import {AI_LANGUAGE_EVENT} from '../lib/chatModel';

const api=vi.hoisted(()=>({get:vi.fn(),save:vi.fn()}));
vi.mock('../../wailsjs/go/main/App',()=>({GetAILanguage:api.get,SetAILanguage:api.save}));
const options=[{code:'',name:'Auto (system language)'},{code:'en',name:'English'},{code:'pt',name:'Portuguese'}];
beforeEach(()=>{api.get.mockReset().mockResolvedValue({selected:'',resolved:'en',options});api.save.mockReset().mockResolvedValue(undefined);});
afterEach(cleanup);
it('loads persisted language and saves a bounded choice, refreshing model guidance',async()=>{
 const changed=vi.fn();window.addEventListener(AI_LANGUAGE_EVENT,changed);
 try {
  const user=userEvent.setup();render(<LanguageSettings />);
  const select=await screen.findByLabelText('AI output language');
  await waitFor(()=>expect(select).toBeEnabled());
  api.get.mockResolvedValue({selected:'pt',resolved:'pt',options});
  await user.selectOptions(select,'pt');
  await waitFor(()=>expect(select).toHaveValue('pt'));
  expect(api.save).toHaveBeenCalledExactlyOnceWith('pt');
  expect(changed).toHaveBeenCalledTimes(1);
  expect(screen.getByText(/Current language: Portuguese/)).toBeInTheDocument();
 } finally {window.removeEventListener(AI_LANGUAGE_EVENT,changed);}
});
it('keeps the saved value and offers retry after persistence failure',async()=>{
 api.save.mockRejectedValueOnce(new Error('Database unavailable'));
 const user=userEvent.setup();render(<LanguageSettings />);
 const select=screen.getByLabelText('AI output language');
 await waitFor(()=>expect(select).toBeEnabled());
 await user.selectOptions(select,'pt');
 expect(await screen.findByRole('alert')).toHaveTextContent('Could not save');
 expect(select).toHaveValue('');expect(select).toBeEnabled();
});
