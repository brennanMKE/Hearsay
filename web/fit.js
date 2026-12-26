// Makes words as large as their box allows. Below a readable size they stop
// shrinking, and the box scrolls.

const rem = () => parseFloat(getComputedStyle(document.documentElement).fontSize);

/** largest is in rem. */
export function fit(box, words, largest = 6) {
  const width = box.clientWidth;
  if (!width || !box.clientHeight) return;
  // Both follow the phone's text size, but leave room for whole words.
  const min = Math.floor(Math.min(1.5 * rem(), width / 7));
  const max = Math.max(min, Math.floor(Math.min(largest * rem(), width / 5)));

  const fits = (size) => {
    words.style.fontSize = `${size}px`;
    return box.scrollHeight <= box.clientHeight && box.scrollWidth <= box.clientWidth;
  };
  box.classList.add("measuring"); // a word may not break to make a size fit
  let low = min, high = max;
  while (low < high) {
    const middle = Math.ceil((low + high) / 2);
    if (fits(middle)) low = middle;
    else high = middle - 1;
  }
  words.style.fontSize = `${low}px`;
  box.classList.remove("measuring");
  showEnds(box);
}

/** Marks a box that has more words above or below, and lets a keyboard scroll it. */
export function showEnds(box) {
  const hidden = box.scrollHeight - box.clientHeight;
  box.toggleAttribute("data-above", box.scrollTop > 1);
  box.toggleAttribute("data-below", hidden - box.scrollTop > 1);
  if (hidden > 1) box.tabIndex = 0;
  else box.removeAttribute("tabindex");
}
