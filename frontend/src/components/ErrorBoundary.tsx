import { Component, type ReactNode } from 'react';
import { UnexpectedError } from './UnexpectedError';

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
    return this.state.hasError ? <UnexpectedError /> : this.props.children;
  }
}
