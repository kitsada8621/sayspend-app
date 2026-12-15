import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Typography from '@mui/material/Typography';

/** The empty state of a list. */
export function EmptyCard({ message }: { message: string }) {
  return (
    <Card sx={{ alignSelf: 'stretch' }}>
      <CardContent sx={{ textAlign: 'center', '&:last-child': { py: 4 } }}>
        <Typography color="text.secondary">{message}</Typography>
      </CardContent>
    </Card>
  );
}
