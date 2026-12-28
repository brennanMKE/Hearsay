// The button that copies a new invite. It is hidden without a script, or where
// the browser can't copy; the link can still be pressed and held.
const button = document.querySelector(".copy");
const link = document.querySelector(".new a");

if (button && link && navigator.clipboard) {
  const label = button.querySelector("span");
  const before = label.textContent;
  let timer;
  button.hidden = false;
  button.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(link.href);
    } catch {
      // Not allowed. Select the link, so that it can be copied by hand.
      getSelection().selectAllChildren(link);
      return;
    }
    label.textContent = button.dataset.copied;
    button.classList.add("copied");
    clearTimeout(timer);
    timer = setTimeout(() => {
      label.textContent = before;
      button.classList.remove("copied");
    }, 4000);
  });
}
