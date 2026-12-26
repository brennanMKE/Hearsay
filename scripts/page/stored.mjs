/** Everything the page has stored in the browser. */
export const stored = (page) => page.evaluate(async () => ({
  local: {...localStorage},
  session: {...sessionStorage},
  cookies: document.cookie,
  databases: (await indexedDB.databases()).map(({name}) => name),
  caches: globalThis.caches ? await caches.keys() : [],
}));
