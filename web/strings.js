// Every word that the page shows or gives a screen reader, by language and
// message. Nothing else in the page may hold words.
//
// These three languages are stand-ins until the first pair is chosen (0005).
// checked: whether somebody who speaks the language has read its text. So far
// nobody has. To add a language, add it here with every message. The sentences
// from notSaved to computerVoice are the notice; keep them short enough to be
// spoken too.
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
      translating: "Translating…", mayBeWrong: "This may be wrong", hearAgain: "Hear it again", hearSlower: "Hear it again, slower",
      introduce: "Hear what this is",
      crossOut: "Cross it out", undo: "Undo", crossedOut: "Crossed out",
      correct: "Correct the words", done: "Done", cancel: "Cancel",
      about: "About Hearsay", understood: "OK",
      notSaved: "Hearsay does not save what you say.",
      sentToAnthropic: "Your words are sent to a company, Anthropic, to be translated. It may keep them for a time.",
      sentToCompany: "Your words are sent to a company to be translated. It may keep them.",
      maybeSent: "Your words may be sent to a company to be translated. It may keep them.",
      mistakes: "It makes mistakes. Check numbers, and do not rely on it in an emergency.",
      computerVoice: "The voice is a computer, not a person.",
      // What went wrong; see problems.js.
      notTranslated: "This was not translated. These are the original words.",
      nothingHeard: "I didn’t hear you. Tap and speak.",
      waiting: "This is taking longer. Please wait.",
      keepSpeaking: "Keep speaking. Your words will appear later.",
      busy: "Hearsay is busy right now.",
      noListening: "Hearsay can’t listen right now.",
      noConnection: "No connection. Check the internet.",
      refused: "Hearsay needs the microphone.",
      allowInSafari: "Tap the symbol in the address bar. Look for the website settings, and allow the microphone.",
      allowInChrome: "Tap the symbol next to the address, then Permissions, and allow the microphone.",
      allowSomewhere: "Look in the settings of the browser or the phone, and allow the microphone.",
      otherBrowser: "The microphone does not work in this browser. Open Hearsay in Safari or Chrome.",
      noMicrophone: "The microphone did not work. Close other apps that may use it, then tap and speak.",
      tooLong: "That was too long. Say it in shorter parts.",
      noTranslating: "Translating is not available right now. These are the original words.",
      sayOtherwise: "This was not translated. Try saying it another way.",
      notYet: "The other person can’t read this in their language yet.",
      signInAgain: "Please sign in again. Nothing here is lost.",
      signIn: "Sign in",
      notAllowed: "This account can’t use Hearsay.",
      more: "More",
      theyFix: "The other person can fix this. One moment, please.",
      moment: "One moment, please.",
      noVoice: "There is no voice for this language.",
      voiceDown: "The voice is not available right now.",
      tapToHear: "Tap the speaker to hear it.",
      unknown: "Something went wrong. Please try again.",
      people: "Who can use Hearsay",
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
      translating: "Traduciendo…", mayBeWrong: "Esto puede estar mal", hearAgain: "Escuchar de nuevo", hearSlower: "Escuchar de nuevo, más despacio",
      introduce: "Escuchar qué es esto",
      crossOut: "Tachar", undo: "Deshacer", crossedOut: "Tachado",
      correct: "Corregir las palabras", done: "Listo", cancel: "Cancelar",
      about: "Acerca de Hearsay", understood: "Entendido",
      notSaved: "Hearsay no guarda lo que usted dice.",
      sentToAnthropic: "Sus palabras se envían a una empresa, Anthropic, para traducirlas. Puede guardarlas por un tiempo.",
      sentToCompany: "Sus palabras se envían a una empresa para traducirlas. Puede guardarlas.",
      maybeSent: "Sus palabras pueden enviarse a una empresa para traducirlas. Puede guardarlas.",
      mistakes: "Comete errores. Compruebe los números y no dependa de Hearsay en una emergencia.",
      computerVoice: "La voz es de una computadora, no de una persona.",
      // What went wrong; see problems.js.
      notTranslated: "Esto no se tradujo. Estas son las palabras originales.",
      nothingHeard: "No le oí. Toque y hable.",
      waiting: "Está tardando más. Espere, por favor.",
      keepSpeaking: "Siga hablando. Sus palabras aparecerán después.",
      busy: "Hearsay está ocupado ahora.",
      noListening: "Hearsay no puede escuchar ahora.",
      noConnection: "No hay conexión. Revise el internet.",
      refused: "Hearsay necesita el micrófono.",
      allowInSafari: "Toque el símbolo en la barra de direcciones. Busque la configuración del sitio web y permita el micrófono.",
      allowInChrome: "Toque el símbolo junto a la dirección, luego Permisos, y permita el micrófono.",
      allowSomewhere: "Busque en los ajustes del navegador o del teléfono y permita el micrófono.",
      otherBrowser: "El micrófono no funciona en este navegador. Abra Hearsay en Safari o Chrome.",
      noMicrophone: "El micrófono no funcionó. Cierre otras aplicaciones que puedan usarlo; luego toque y hable.",
      tooLong: "Fue demasiado largo. Dígalo en partes más cortas.",
      noTranslating: "Ahora no se puede traducir. Estas son las palabras originales.",
      sayOtherwise: "Esto no se tradujo. Intente decirlo de otra manera.",
      notYet: "La otra persona todavía no puede leer esto en su idioma.",
      signInAgain: "Inicie sesión de nuevo. Aquí no se pierde nada.",
      signIn: "Iniciar sesión",
      notAllowed: "Esta cuenta no puede usar Hearsay.",
      more: "Más",
      theyFix: "La otra persona puede resolverlo. Un momento, por favor.",
      moment: "Un momento, por favor.",
      noVoice: "No hay voz para este idioma.",
      voiceDown: "La voz no está disponible ahora.",
      tapToHear: "Toque el altavoz para escuchar.",
      unknown: "Algo salió mal. Inténtelo de nuevo.",
      people: "Quién puede usar Hearsay",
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
      translating: "جارٍ الترجمة…", mayBeWrong: "قد يكون هذا خطأ", hearAgain: "استمع مرة أخرى", hearSlower: "استمع مرة أخرى ببطء",
      introduce: "استمع لتعرف ما هذا",
      crossOut: "شطب", undo: "تراجع", crossedOut: "مشطوب",
      correct: "تصحيح الكلمات", done: "تم", cancel: "إلغاء",
      about: "حول Hearsay", understood: "حسنًا",
      notSaved: "لا يحفظ Hearsay ما تقوله.",
      sentToAnthropic: "تُرسَل كلماتك إلى شركة Anthropic لترجمتها. وقد تحتفظ بها لفترة.",
      sentToCompany: "تُرسَل كلماتك إلى شركة لترجمتها. وقد تحتفظ بها.",
      maybeSent: "قد تُرسَل كلماتك إلى شركة لترجمتها. وقد تحتفظ بها.",
      mistakes: "يرتكب أخطاء. تحقّق من الأرقام، ولا تعتمد عليه في حالات الطوارئ.",
      computerVoice: "الصوت صوت حاسوب، وليس صوت إنسان.",
      // What went wrong; see problems.js.
      notTranslated: "لم تتم ترجمة هذا. هذه هي الكلمات الأصلية.",
      nothingHeard: "لم أسمعك. اضغط وتكلّم.",
      waiting: "يستغرق هذا وقتًا أطول. انتظر من فضلك.",
      keepSpeaking: "واصل الكلام. ستظهر كلماتك لاحقًا.",
      busy: "‏Hearsay مشغول الآن.",
      noListening: "لا يستطيع Hearsay الاستماع الآن.",
      noConnection: "لا يوجد اتصال. تحقّق من الإنترنت.",
      refused: "يحتاج Hearsay إلى الميكروفون.",
      allowInSafari: "اضغط الرمز في شريط العنوان. ابحث عن إعدادات موقع الويب، واسمح بالميكروفون.",
      allowInChrome: "اضغط الرمز بجانب العنوان، ثم الأذونات، واسمح بالميكروفون.",
      allowSomewhere: "ابحث في إعدادات المتصفح أو الهاتف، واسمح بالميكروفون.",
      otherBrowser: "لا يعمل الميكروفون في هذا المتصفح. افتح Hearsay في Safari أو Chrome.",
      noMicrophone: "لم يعمل الميكروفون. أغلق التطبيقات الأخرى التي قد تستخدمه، ثم اضغط وتكلّم.",
      tooLong: "كان ذلك طويلًا جدًا. قله في أجزاء أقصر.",
      noTranslating: "الترجمة غير متاحة الآن. هذه هي الكلمات الأصلية.",
      sayOtherwise: "لم تتم ترجمة هذا. حاول قوله بطريقة أخرى.",
      notYet: "لا يستطيع الشخص الآخر قراءة هذا بلغته بعد.",
      signInAgain: "سجّل الدخول مرة أخرى. لن يضيع شيء هنا.",
      signIn: "تسجيل الدخول",
      notAllowed: "لا يمكن لهذا الحساب استخدام Hearsay.",
      more: "المزيد",
      theyFix: "يستطيع الشخص الآخر حلّ هذا. لحظة من فضلك.",
      moment: "لحظة من فضلك.",
      noVoice: "لا يوجد صوت لهذه اللغة.",
      voiceDown: "الصوت غير متاح الآن.",
      tapToHear: "اضغط على مكبّر الصوت لتستمع.",
      unknown: "حدث خطأ ما. حاول مرة أخرى.",
      people: "من يمكنه استخدام Hearsay",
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
