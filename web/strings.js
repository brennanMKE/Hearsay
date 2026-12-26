// Every word that the page shows or gives a screen reader, by language and
// message. Nothing else in the page may hold words.
//
// These three languages are stand-ins until the first pair is chosen (0005).
// checked: whether somebody who speaks the language has read its text. So far
// nobody has. To add a language, add it here with every message. letter is one
// that its readers know well: it is the symbol for the size of the text.

const written = {
  en: {
    dir: "ltr", checked: false,
    text: {
      name: "English", prompt: "Tap and speak", speak: "Speak", clear: "Clear",
      choose: "Choose your language", other: "The other person chooses their language", loses: "This clears the conversation",
      back: "Back", retry: "Try again", failed: "The languages did not load",
      wait: "Wait…", speakNow: "Speak now", finish: "Finish",
      letter: "A", size: "Text size", turn: "Turn the top half around",
    },
  },
  es: {
    dir: "ltr", checked: false,
    text: {
      name: "Español", prompt: "Toque y hable", speak: "Hablar", clear: "Borrar",
      choose: "Elija su idioma", other: "La otra persona elige su idioma", loses: "Se borrará la conversación",
      back: "Volver", retry: "Intentar de nuevo", failed: "No se pudieron cargar los idiomas",
      wait: "Espere…", speakNow: "Hable ahora", finish: "Terminar",
      letter: "A", size: "Tamaño del texto", turn: "Girar la mitad de arriba",
    },
  },
  ar: {
    dir: "rtl", checked: false,
    text: {
      name: "العربية", prompt: "اضغط وتكلّم", speak: "تكلّم", clear: "مسح",
      choose: "اختر لغتك", other: "يختار الشخص الآخر لغته", loses: "سيتم مسح المحادثة",
      back: "رجوع", retry: "حاول مرة أخرى", failed: "تعذّر تحميل اللغات",
      wait: "انتظر…", speakNow: "تكلّم الآن", finish: "إنهاء",
      letter: "ع", size: "حجم النص", turn: "أدر النصف العلوي",
    },
  },
};

/** The codes of the languages that the page is written in. */
export const languages = Object.keys(written);

/** The messages that every language must have. */
export const messages = Object.keys(written.en.text);

/** Whether somebody who speaks the language has checked its text. */
export const checked = (language) => known(language).checked;

/** "ltr" or "rtl". */
export const direction = (language) => known(language).dir;

/** The words of a message, such as say("es", "clear"). */
export function say(language, message) {
  const words = known(language).text[message];
  if (!words) throw new Error(`no ${message} in ${language}`);
  return words;
}

function known(language) {
  if (!Object.hasOwn(written, language)) throw new Error("the page is not written in that language");
  return written[language];
}
