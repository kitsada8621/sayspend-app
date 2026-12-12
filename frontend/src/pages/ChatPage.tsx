import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import CircularProgress from '@mui/material/CircularProgress';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate, useParams } from 'react-router';
import { ChatComposer } from '../components/ChatComposer';
import { ChatLockBanner } from '../components/ChatLockBanner';
import { ChatMessages } from '../components/ChatMessages';
import { PageTitle } from '../components/PageTitle';
import { QuickAddExpense } from '../components/QuickAddExpense';
import { useMessages, useReply, useReplyFailure, useSendMessage } from '../hooks/useChat';
import { useConsent, useLlmSettings } from '../hooks/useLlm';
import { chatLock } from '../services/chat';

const PROMPTS = ['spent', 'forecast', 'list'] as const;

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
  const failure = history.error?.message ?? consent.error?.message ?? settings.error?.message ?? error ?? replyFailure;

  function submit(content: string) {
    void send(conversationId, content.trim(), (id) => {
      setDraft('');
      // Not when the User has moved on to another page meanwhile.
      if (!conversationId && shown.current) void navigate(`/chat/${id}`);
    });
  }

  return (
    <Stack spacing={2} sx={{ minHeight: (theme) => `calc(100dvh - ${theme.spacing(14)})`, maxWidth: 'md', mx: 'auto' }}>
      <PageTitle title={t('common:nav.chat')} />
      <Box sx={{ flexGrow: 1 }}>
        {loading && <CircularProgress aria-label={t('common:loading')} />}
        {history.hasPreviousPage && (
          <Button loading={history.isFetchingPreviousPage} onClick={() => void history.fetchPreviousPage()}>
            {t('common:chat.earlier')}
          </Button>
        )}
        {empty ? (
          <Stack spacing={2} sx={{ alignItems: 'center', textAlign: 'center', py: 6 }}>
            <Typography variant="h5" component="p">
              {t('common:chat.welcome')}
            </Typography>
            <Stack spacing={1}>
              {PROMPTS.map((prompt) => (
                <Button
                  key={prompt}
                  variant="outlined"
                  disabled={disabled}
                  onClick={() => submit(t(`common:chat.prompts.${prompt}`))}
                >
                  {t(`common:chat.prompts.${prompt}`)}
                </Button>
              ))}
            </Stack>
          </Stack>
        ) : (
          <ChatMessages messages={messages} reply={reply} />
        )}
      </Box>
      <Stack spacing={1} sx={{ position: 'sticky', bottom: 0, py: 1, bgcolor: 'background.default' }}>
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
        <ChatComposer
          value={draft}
          disabled={disabled}
          replying={!!reply}
          stoppable={!!reply?.accepted}
          onChange={setDraft}
          onSend={() => submit(draft)}
          onStop={() => conversationId && stop(conversationId)}
        />
      </Stack>
      {opening > 0 && <QuickAddExpense key={opening} open={adding} onClose={() => setAdding(false)} />}
    </Stack>
  );
}
