import { ThemeProvider } from '@mui/material/styles';
import TextField from '@mui/material/TextField';
import { render, screen } from '@testing-library/react';
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { theme } from './theme';

// Section 9.2 of ui-prototype.md: content is at least 14px, secondary text at least 12px.
const SECONDARY_MIN = 12;
const FIELD_PX = 16;

function sources(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) return sources(path);
    return /\.tsx?$/.test(name) && !/\.test\./.test(name) ? [path] : [];
  });
}

describe('minimum text sizes', () => {
  it('has no hardcoded font size below the secondary minimum', () => {
    const small: string[] = [];
    for (const file of sources(join(__dirname, '..'))) {
      const text = readFileSync(file, 'utf8');
      for (const match of text.matchAll(/fontSize\s*[:=]\s*(\{[^}]*\}|\d+)/g)) {
        for (const size of match[1].match(/\d+/g) ?? []) {
          if (Number(size) < SECONDARY_MIN) small.push(`${file}: ${match[0]}`);
        }
      }
    }
    expect(small).toEqual([]);
  });

  it('sets the text in a field to 16px so a phone does not zoom in', () => {
    render(
      <ThemeProvider theme={theme}>
        <TextField label="Name" />
      </ThemeProvider>,
    );
    const input = screen.getByLabelText('Name');
    expect(parseFloat(getComputedStyle(input).fontSize)).toBe(FIELD_PX);
  });
});
