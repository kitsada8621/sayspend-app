import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  acceptConsent,
  consentState,
  llmSettings,
  removeLlmApiKey,
  saveLlmSettings,
  testLlmSettings,
  withdrawConsent,
} from '../services/llm';
import { fieldErrorsOf } from './fieldErrors';

const SETTINGS_KEY = ['llm-settings'];
const CONSENT_KEY = ['consent'];

export function useLlmSettings() {
  return useQuery({ queryKey: SETTINGS_KEY, queryFn: llmSettings, retry: false });
}

export function useConsent() {
  return useQuery({ queryKey: CONSENT_KEY, queryFn: consentState, retry: false });
}

// Every change makes what it touched stale, also a refused one.
function useInvalidatingMutation<Variables>(mutationFn: (variables: Variables) => Promise<void>, queryKey: string[]) {
  const queryClient = useQueryClient();
  return useMutation({ mutationFn, onSettled: () => queryClient.invalidateQueries({ queryKey }) });
}

export function useSaveLlmSettings() {
  const mutation = useInvalidatingMutation(saveLlmSettings, SETTINGS_KEY);
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}

export function useTestLlmSettings() {
  const mutation = useMutation({ mutationFn: testLlmSettings });
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}

export function useRemoveLlmApiKey() {
  return useInvalidatingMutation(removeLlmApiKey, SETTINGS_KEY);
}

export function useAcceptConsent() {
  return useInvalidatingMutation(acceptConsent, CONSENT_KEY);
}

export function useWithdrawConsent() {
  return useInvalidatingMutation<void>(withdrawConsent, CONSENT_KEY);
}
