import { lengthOf } from './lengthOf';

// The API contract's limit, in characters.
const MAX_NAME_LENGTH = 50;

/** The i18n key of what is wrong with a name, if anything. */
export function labelNameError(name: string) {
  const length = lengthOf(name.trim());
  if (length === 0) return 'common:labels.error.required';
  if (length > MAX_NAME_LENGTH) return 'common:labels.error.tooLong';
  return null;
}
