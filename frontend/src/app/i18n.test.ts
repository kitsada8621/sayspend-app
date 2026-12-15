import { describe, expect, it } from 'vitest';

const modules = import.meta.glob<Record<string, unknown>>('../locales/*/*.json', { eager: true, import: 'default' });

function keysOf(value: unknown, prefix: string): string[] {
  if (typeof value !== 'object' || value === null) return [prefix];
  return Object.entries(value).flatMap(([key, child]) => keysOf(child, `${prefix}.${key}`));
}

function keysFor(language: string): string[] {
  return Object.entries(modules)
    .filter(([path]) => path.includes(`/${language}/`))
    .flatMap(([path, content]) => keysOf(content, path.slice(path.lastIndexOf('/') + 1)))
    .sort();
}

describe('locales', () => {
  it('th and en have identical key sets', () => {
    expect(keysFor('th')).not.toHaveLength(0);
    expect(keysFor('th')).toEqual(keysFor('en'));
  });
});
