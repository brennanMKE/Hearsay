// The button for an owner to invite somebody. It takes the place of the one that
// clears, so there is no conversation yet that leaving the page would end.

import {direction, say} from "./strings.js";

/** @param {() => string | undefined} accountsPage see offers.js */
export function createInvite(page, conversation, accountsPage) {
  const link = page.querySelector(".invite");
  return {
    draw() {
      const {main, latest} = conversation;
      const address = accountsPage();
      link.hidden = !address || Boolean(latest);
      if (link.hidden) return;
      link.href = address;
      link.lang = main;
      link.dir = direction(main);
      link.title = link.querySelector("span").textContent = say(main, "invite");
    },
  };
}
