import Avatar from '@mui/material/Avatar';
import type { User } from '../types/auth';

/** What the User is called: the display name, else the email. */
export function nameOf({ displayName, email }: Pick<User, 'displayName' | 'email'>) {
  return displayName || email;
}

/** The first letter of the User's display name, else of their email, at the given size. */
export function UserAvatar({ user, size }: { user: Pick<User, 'displayName' | 'email'> | null; size: number | { xs: number; sm: number } }) {
  return (
    <Avatar
      aria-hidden
      sx={{ width: size, height: size, fontSize: 12, fontWeight: 700, bgcolor: 'secondary.main', color: 'secondary.contrastText' }}
    >
      {user && nameOf(user).charAt(0).toUpperCase()}
    </Avatar>
  );
}
