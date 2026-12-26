import {say} from "../../web/strings.js";

/** What a half invites its person to do, and below it the same in the main language. */
export const prompt = (language, message = "prompt", main = "en") =>
  say(language, message) + (language === main ? "" : say(main, message));
