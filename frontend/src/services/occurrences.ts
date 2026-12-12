// The Fixed Cost checklist of a Month of the logged-in User.
import { getOccurrences, patchOccurrence } from '../api/occurrences';
import type { OccurrenceChanges } from '../types/occurrence';

export async function listOccurrences(month: string, page: number, pageSize: number) {
  const { data = [], meta } = await getOccurrences(month, page, pageSize);
  return { items: data, totalItems: Number(meta?.totalItems ?? 0) };
}

export async function setOccurrence(fixedCostId: string, month: string, changes: OccurrenceChanges) {
  await patchOccurrence(fixedCostId, month, changes);
}
