// The Categories and Payment Methods of the logged-in User.
import { deleteLabel, getLabels, postLabel, putLabel } from '../api/labels';
import type { LabelKind } from '../types/label';

export async function listLabels(kind: LabelKind, page: number, pageSize: number) {
  const { data = [], meta } = await getLabels(kind, page, pageSize);
  return { labels: data, totalItems: Number(meta?.totalItems ?? 0) };
}

// Every Label, for the choices of a filter or a form. The API gives at most 100 at a time.
export async function listAllLabels(kind: LabelKind) {
  const all = [];
  for (let page = 1; ; page++) {
    const { labels, totalItems } = await listLabels(kind, page, 100);
    all.push(...labels);
    if (labels.length === 0 || all.length >= totalItems) return all;
  }
}

// Without an id it creates one.
export async function saveLabel(kind: LabelKind, id: string | undefined, name: string) {
  if (id) await putLabel(kind, id, name.trim());
  else await postLabel(kind, name.trim());
}

export async function removeLabel(kind: LabelKind, id: string) {
  await deleteLabel(kind, id);
}
