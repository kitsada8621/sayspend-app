import Alert from '@mui/material/Alert';
import { Component, type ReactNode } from 'react';
import { Translation } from 'react-i18next';

interface Props {
  children: ReactNode;
}

interface State {
  hasError: boolean;
}

// Error boundaries are the one case React only supports as a class.
export class ErrorBoundary extends Component<Props, State> {
  state: State = { hasError: false };

  static getDerivedStateFromError(): State {
    return { hasError: true };
  }

  render() {
    if (!this.state.hasError) return this.props.children;
    return <Translation>{(t) => <Alert severity="error">{t('common:error.unexpected')}</Alert>}</Translation>;
  }
}
