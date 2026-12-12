import Typography from '@mui/material/Typography';

export function PageTitle({ title }: { title: string }) {
  return (
    <Typography variant="h4" component="h1">
      {title}
    </Typography>
  );
}
