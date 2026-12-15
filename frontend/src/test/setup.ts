import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';
import { resetSession } from '../services/session';
import { setViewport } from './viewport';

setViewport({ width: 1280, dark: false });

afterEach(() => {
  cleanup();
  localStorage.clear();
  resetSession();
  setViewport({ width: 1280, dark: false });
});
