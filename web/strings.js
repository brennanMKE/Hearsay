// Every word that the page shows or gives a screen reader, by language and
// message. Nothing else in the page may hold words.
//
// These three languages are stand-ins until the first pair is chosen (0005).
// checked: whether somebody who speaks the language has read its text. So far
// nobody has. To add a language, add it here with every message. The sentences
// from notSaved on are the notice; keep them short enough to be spoken too.
// letter is one that its readers know well: it is the symbol for the text size.

const written = {
  en: {
    dir: "ltr", checked: false,
    text: {
      name: "English", prompt: "Tap and speak", speak: "Speak", clear: "Clear",
      choose: "Choose your language", other: "The other person chooses their language", loses: "This clears the conversation",
      back: "Back", retry: "Try again", failed: "The languages did not load",
      wait: "Wait…", speakNow: "Speak now", finish: "Finish",
      letter: "A", size: "Text size", turn: "Turn the top half around",
      translating: "Translating…", notTranslated: "Not translated", mayBeWrong: "This may be wrong", hearAgain: "Hear it again",
      crossOut: "Cross it out", undo: "Undo", crossedOut: "Crossed out",
      correct: "Correct the words", done: "Done", cancel: "Cancel",
      about: "About Hearsay", understood: "OK",
      notSaved: "Hearsay does not save what you say.",
      sentToAnthropic: "Your words are sent to a company, Anthropic, to be translated. It may keep them for a time.",
      sentToCompany: "Your words are sent to a company to be translated. It may keep them.",
      maybeSent: "Your words may be sent to a company to be translated. It may keep them.",
      mistakes: "It makes mistakes. Check numbers, and do not rely on it in an emergency.",
      computerVoice: "The voice is a computer, not a person.",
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
      translating: "Traduciendo…", notTranslated: "No se tradujo", mayBeWrong: "Esto puede estar mal", hearAgain: "Escuchar de nuevo",
      crossOut: "Tachar", undo: "Deshacer", crossedOut: "Tachado",
      correct: "Corregir las palabras", done: "Listo", cancel: "Cancelar",
      about: "Acerca de Hearsay", understood: "Entendido",
      notSaved: "Hearsay no guarda lo que usted dice.",
      sentToAnthropic: "Sus palabras se envían a una empresa, Anthropic, para traducirlas. Puede guardarlas por un tiempo.",
      sentToCompany: "Sus palabras se envían a una empresa para traducirlas. Puede guardarlas.",
      maybeSent: "Sus palabras pueden enviarse a una empresa para traducirlas. Puede guardarlas.",
      mistakes: "Comete errores. Compruebe los números y no dependa de Hearsay en una emergencia.",
      computerVoice: "La voz es de una computadora, no de una persona.",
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
      translating: "جارٍ الترجمة…", notTranslated: "لم تتم الترجمة", mayBeWrong: "قد يكون هذا خطأ", hearAgain: "استمع مرة أخرى",
      crossOut: "شطب", undo: "تراجع", crossedOut: "مشطوب",
      correct: "تصحيح الكلمات", done: "تم", cancel: "إلغاء",
      about: "حول Hearsay", understood: "حسنًا",
      notSaved: "لا يحفظ Hearsay ما تقوله.",
      sentToAnthropic: "تُرسَل كلماتك إلى شركة Anthropic لترجمتها. وقد تحتفظ بها لفترة.",
      sentToCompany: "تُرسَل كلماتك إلى شركة لترجمتها. وقد تحتفظ بها.",
      maybeSent: "قد تُرسَل كلماتك إلى شركة لترجمتها. وقد تحتفظ بها.",
      mistakes: "يرتكب أخطاء. تحقّق من الأرقام، ولا تعتمد عليه في حالات الطوارئ.",
      computerVoice: "الصوت صوت حاسوب، وليس صوت إنسان.",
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
