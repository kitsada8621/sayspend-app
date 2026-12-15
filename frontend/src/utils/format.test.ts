import { afterEach, describe, expect, it, vi } from 'vitest';
import { formatTimestampDay } from './format';

describe('formatTimestampDay', () => {
  afterEach(() => vi.unstubAllEnvs());

  it("gives the day in the User's own timezone", () => {
    vi.stubEnv('TZ', 'Asia/Bangkok');

    expect(formatTimestampDay('2026-12-11T18:00:00Z', 'en')).toBe('Dec 12, 2026');
  });
});
