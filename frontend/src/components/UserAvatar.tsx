import Avatar from '@mui/material/Avatar';

/** The first letter of the User's email, at the given size. */
export function UserAvatar({ email, size }: { email: string; size: number | { xs: number; sm: number } }) {
  return (
    <Avatar
      aria-hidden
      sx={{ width: size, height: size, fontSize: 12, fontWeight: 700, bgcolor: 'secondary.main', color: 'secondary.contrastText' }}
    >
      {email.charAt(0).toUpperCase()}
    </Avatar>
  );
}
