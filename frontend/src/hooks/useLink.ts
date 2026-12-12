import { keepPreviousData, useMutation, useQuery } from '@tanstack/react-query';
import { acceptLink, checkLink, isDeadLink } from '../services/links';
import { fieldErrorsOf } from './fieldErrors';

/** Checks a one-time link and sets a password through it. */
export function useLink(token: string, language: string) {
  const info = useQuery({
    // The language is part of the key: the server words its refusal in it.
    queryKey: ['link', token, language],
    queryFn: () => checkLink(token),
    enabled: token !== '',
    placeholderData: keepPreviousData,
    retry: false,
    // Asking again after the link was used would only report that it was.
    staleTime: Infinity,
    gcTime: 0,
  });
  const accept = useMutation({ mutationFn: acceptLink });
  const dead = [accept.error, info.error].find(isDeadLink);

  return { info, accept: { ...accept, fieldErrors: fieldErrorsOf(accept.error) }, dead };
}
