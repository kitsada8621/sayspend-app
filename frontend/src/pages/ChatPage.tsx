import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import CircularProgress from '@mui/material/CircularProgress';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { LockKeyhole } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate, useParams } from 'react-router';
import { ChatComposer } from '../components/ChatComposer';
import { ChatLockBanner } from '../components/ChatLockBanner';
import { ChatMessages } from '../components/ChatMessages';
import { ChatWelcome } from '../components/ChatWelcome';
import { PromptChips } from '../components/PromptChips';
import { QuickAddExpense } from '../components/QuickAddExpense';
import { useMessages, useReply, useReplyFailure, useSendMessage } from '../hooks/useChat';
import { useConsent, useLlmSettings } from '../hooks/useLlm';
import { chatLock } from '../services/chat';

export function ChatPage() {
  const { conversationId } = useParams();
  // Every Conversation starts with its own input and errors.
  return <Chat key={conversationId ?? 'new'} conversationId={conversationId} />;
}

function Chat({ conversationId }: { conversationId?: string }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const reply = useReply(conversationId);
  const history = useMessages(conversationId, !!reply);
  const replyFailure = useReplyFailure(conversationId);
  const consent = useConsent();
  const settings = useLlmSettings();
  const { send, stop, starting, error } = useSendMessage();
  const [draft, setDraft] = useState('');
  const [adding, setAdding] = useState(false);
  // Every opening of the form gets a new number, which is its key.
  const [opening, setOpening] = useState(0);
  const shown = useRef(true);
  useEffect(() => {
    shown.current = true;
    return () => void (shown.current = false);
  }, []);

  const messages = history.data?.pages.flatMap((page) => page.messages) ?? [];
  const known = !!consent.data && settings.data !== undefined;
  const lock = consent.data && settings.data !== undefined ? chatLock(settings.data, consent.data) : null;
  const loading = !!conversationId && !history.data && !reply && !history.error;
  const disabled = !known || !!lock || loading || starting || !!history.error;
  const empty = !conversationId || (!!history.data && messages.length === 0 && !reply);
  const end = useRef<HTMLDivElement>(null);
  const lastId = messages.at(-1)?.id;
  const failure = history.error?.message ?? consent.error?.message ?? settings.error?.message ?? error ?? replyFailure;

  // Follows the conversation as it grows, but not when earlier messages are added above. The
  // end of the page is below the composer, so nothing stays hidden behind it.
  useEffect(() => {
    if (lastId || reply) end.current?.scrollIntoView?.({ block: 'nearest' });
  }, [lastId, reply?.text, reply?.proposals.length]); // eslint-disable-line react-hooks/exhaustive-deps

  function submit(content: string) {
    void send(conversationId, content.trim(), (id) => {
      setDraft('');
      // Not when the User has moved on to another page meanwhile.
      if (!conversationId && shown.current) void navigate(`/chat/${id}`);
    });
  }

  return (
    // The mockup's chat has its own paddings, in place of those around every page.
    <Box sx={{ display: 'flex', flexDirection: 'column', flexGrow: 1, m: -3 }}>
      <Box
        sx={{
          display: 'flex',
          flexDirection: 'column',
          flexGrow: 1,
          width: '100%',
          maxWidth: 900,
          mx: 'auto',
          px: { xs: '13px', sm: '30px' },
          pt: { xs: '7px', sm: '13px' },
        }}
      >
        <Box
          sx={{
            display: 'flex',
            justifyContent: 'flex-end',
            alignItems: 'center',
            gap: 0.75,
            minHeight: { xs: 22, sm: 28 },
            color: 'text.secondary',
          }}
        >
          <LockKeyhole size={13} aria-hidden />
          <Typography sx={{ fontSize: 10 }}>{t('common:chat.privacy')}</Typography>
        </Box>
        <Box sx={{ display: 'flex', flexDirection: 'column', flexGrow: 1, py: { xs: '18px', sm: 3 } }}>
          {loading && <CircularProgress aria-label={t('common:loading')} />}
          {history.hasPreviousPage && (
            <Button
              loading={history.isFetchingPreviousPage}
              onClick={() => void history.fetchPreviousPage()}
              sx={{ alignSelf: 'center', mb: 2 }}
            >
              {t('common:chat.earlier')}
            </Button>
          )}
          {empty ? <ChatWelcome /> : <ChatMessages messages={messages} reply={reply} />}
        </Box>
        <Stack spacing={1} sx={{ position: 'sticky', bottom: 0, pt: '5px', pb: { xs: '12px', sm: '18px' }, bgcolor: 'background.default' }}>
          {failure && <Alert severity="error">{failure}</Alert>}
          {lock && (
            <ChatLockBanner
              lock={lock}
              onAdd={() => {
                setOpening((current) => current + 1);
                setAdding(true);
              }}
            />
          )}
          {empty && <PromptChips disabled={disabled} onPick={submit} />}
          <Box>
            <ChatComposer
              value={draft}
              disabled={disabled}
              replying={!!reply}
              stoppable={!!reply?.accepted}
              onChange={setDraft}
              onSend={() => submit(draft)}
              onStop={() => conversationId && stop(conversationId)}
            />
            <Typography sx={{ fontSize: { xs: 8, sm: 9 }, color: 'text.secondary', textAlign: 'center', mt: { xs: '7px', sm: '9px' } }}>
              {t('common:chat.disclaimer')}
            </Typography>
          </Box>
        </Stack>
        <div ref={end} />
      </Box>
      {opening > 0 && <QuickAddExpense key={opening} open={adding} onClose={() => setAdding(false)} />}
    </Box>
  );
}
