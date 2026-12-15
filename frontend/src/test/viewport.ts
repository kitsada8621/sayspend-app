// jsdom has no layout, so media queries are answered from these values.
export function setViewport({ width, dark }: { width: number; dark: boolean }) {
  window.matchMedia = (query) => {
    const minWidth = /min-width:\s*([\d.]+)px/.exec(query);
    const matches = minWidth ? width >= Number(minWidth[1]) : query.includes('prefers-color-scheme: dark') && dark;
    return {
      matches,
      media: query,
      onchange: null,
      addListener: () => {},
      removeListener: () => {},
      addEventListener: () => {},
      removeEventListener: () => {},
      dispatchEvent: () => false,
    };
  };
}
