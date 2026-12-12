// The Categories and Payment Methods of the logged-in User.
import { deleteLabel, getLabels, postLabel, putLabel } from '../api/labels';
import type { LabelKind } from '../types/label';

export async function listLabels(kind: LabelKind, page: number, pageSize: number) {
  const { data = [], meta } = await getLabels(kind, page, pageSize);
  return { labels: data, totalItems: Number(meta?.totalItems ?? 0) };
}

// Without an id it creates one.
export async function saveLabel(kind: LabelKind, id: string | undefined, name: string) {
  if (id) await putLabel(kind, id, name.trim());
  else await postLabel(kind, name.trim());
}

export async function removeLabel(kind: LabelKind, id: string) {
  await deleteLabel(kind, id);
}
