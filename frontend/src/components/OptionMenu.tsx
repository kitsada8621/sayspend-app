import IconButton from '@mui/material/IconButton';
import Menu from '@mui/material/Menu';
import MenuItem from '@mui/material/MenuItem';
import type { LucideIcon } from 'lucide-react';
import { useState } from 'react';

interface Props<T extends string> {
  label: string;
  icon: LucideIcon;
  options: { value: T; label: string }[];
  selected: string | undefined;
  onSelect: (value: T) => void;
}

// An icon button that opens a single-choice menu.
export function OptionMenu<T extends string>({ label, icon: Icon, options, selected, onSelect }: Props<T>) {
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);

  return (
    <>
      <IconButton aria-label={label} title={label} aria-haspopup="menu" onClick={(event) => setAnchor(event.currentTarget)}>
        <Icon />
      </IconButton>
      <Menu anchorEl={anchor} open={anchor !== null} onClose={() => setAnchor(null)}>
        {options.map((option) => (
          <MenuItem
            key={option.value}
            selected={option.value === selected}
            onClick={() => {
              onSelect(option.value);
              setAnchor(null);
            }}
          >
            {option.label}
          </MenuItem>
        ))}
      </Menu>
    </>
  );
}
