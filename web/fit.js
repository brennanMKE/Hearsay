// Makes words as large as their box allows. Below a readable size they stop
// shrinking, and the box scrolls. Someone can also ask for larger words than
// fit, and then it scrolls sooner.

const rem = () => parseFloat(getComputedStyle(document.documentElement).fontSize);

/**
 * largest is in rem, for words that fit. larger multiplies the size that fits,
 * as far as whole words and two lines have room.
 */
export function fit(box, words, largest = 6, larger = 1) {
  const width = box.clientWidth;
  if (!width || !box.clientHeight) return;
  // Both follow the phone's text size, but leave room for whole words.
  const min = Math.floor(Math.min(1.5 * rem(), width / 7));
  const max = Math.max(min, Math.floor(Math.min(largest * rem(), width / 5)));

  const isWhole = (size) => {
    words.style.fontSize = `${size}px`;
    return box.scrollWidth <= box.clientWidth;
  };
  const fits = (size) => isWhole(size) && box.scrollHeight <= box.clientHeight;
  box.classList.add("measuring"); // a word may not break to make a size fit
  let size = highest(min, max, fits);
  if (larger > 1) {
    const {fontSize, lineHeight} = getComputedStyle(words);
    const twoLines = box.clientHeight / 2 / (parseFloat(lineHeight) / parseFloat(fontSize));
    size = highest(size, Math.floor(Math.min(size * larger, twoLines)), isWhole);
  }
  words.style.fontSize = `${size}px`;
  box.classList.remove("measuring");
  showEnds(box);
}

/** The highest number that is good. low counts as good. */
function highest(low, high, good) {
  while (low < high) {
    const middle = Math.ceil((low + high) / 2);
    if (good(middle)) low = middle;
    else high = middle - 1;
  }
  return low;
}

/** Marks a box that has more words above or below, and lets a keyboard scroll it. */
export function showEnds(box) {
  const hidden = box.scrollHeight - box.clientHeight;
  box.toggleAttribute("data-above", box.scrollTop > 1);
  box.toggleAttribute("data-below", hidden - box.scrollTop > 1);
  if (hidden > 1) box.tabIndex = 0;
  else box.removeAttribute("tabindex");
}
