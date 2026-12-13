import Box from '@mui/material/Box';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';

// What a model writes can be steered by the data it read. An image or a link could carry
// that data to another site, so neither is rendered.
const BLOCKED = ['img', 'a'];

export function Markdown({ text }: { text: string }) {
  return (
    <Box
      sx={{
        overflowWrap: 'anywhere',
        '& p': { my: 1 },
        '& > :first-child': { mt: 0 },
        '& > :last-child': { mb: 0 },
        '& pre': { overflowX: 'auto' },
        '& table': { borderCollapse: 'collapse', my: 1 },
        '& th, & td': { border: 1, borderColor: 'divider', px: 1.5, py: 0.5 },
        '& th': { bgcolor: 'background.paper' },
      }}
    >
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        disallowedElements={BLOCKED}
        unwrapDisallowed
        // A wide table scrolls on its own, not the page.
        components={{
          table: ({ children }) => (
            <Box sx={{ overflowX: 'auto' }}>
              <table>{children}</table>
            </Box>
          ),
        }}
      >
        {text}
      </ReactMarkdown>
    </Box>
  );
}
