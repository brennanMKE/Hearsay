// Calls idle after a time without use. A phone stops timers while it is locked
// or the page is hidden, so check() has to be called when somebody comes back,
// and used() checks before it starts the time again.

export function createIdle(limit, idle) {
  let last = Date.now();
  let timer = 0;

  function wait() {
    clearTimeout(timer);
    const left = Math.min(limit, last + limit - Date.now());
    timer = setTimeout(check, Math.max(0, left));
  }
  function check() {
    if (Date.now() - last >= limit) {
      last = Date.now();
      idle();
    }
    wait();
  }
  function used() {
    check();
    last = Date.now();
    wait();
  }
  wait();
  return {check, used};
}
