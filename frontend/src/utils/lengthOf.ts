// The server counts characters, not UTF-16 units.
export const lengthOf = (value: string) => [...value].length;
