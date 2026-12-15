// The Occurrences of a Month of the logged-in User.
import { getOccurrences } from '../api/occurrences';

export async function listOccurrences(month: string, page: number, pageSize: number) {
  const { data = [], meta } = await getOccurrences(month, page, pageSize);
  return { items: data, totalItems: Number(meta?.totalItems ?? 0) };
}
