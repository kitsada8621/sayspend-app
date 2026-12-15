import { lengthOf } from './lengthOf';

const MAX_DISPLAY_NAME_LENGTH = 100;

export type DisplayNameError = 'blank' | 'tooLong';

/** What the server refuses, so that the User is told without waiting. An empty name clears it. */
export function checkDisplayName(value: string): DisplayNameError | null {
  const name = value.trim();
  if (value !== '' && name === '') return 'blank';
  return lengthOf(name) > MAX_DISPLAY_NAME_LENGTH ? 'tooLong' : null;
}
