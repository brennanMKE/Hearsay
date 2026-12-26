// Every sentence that is said in the tests. After each case, none of them may
// be in the browser's storage, the address, the title, the console or the
// server's log, so use sentences from here.

export const said = {
  es: {
    short: "¿Dónde está la farmacia?",
    more: "Necesito algo para la tos.",
    misheard: "¿Dónde está la armonía?",
    answer: "Está enfrente, al lado del banco.",
    times: "Mi cita es a las nueve menos cuarto, el 14 de mayo. Cuesta 1.250,50 euros.",
    long: "Buenas tardes. Mi hermana tiene cita con la doctora el jueves por la mañana, pero el autobús de las nueve ya no pasa por nuestra calle y tendríamos que caminar casi dos kilómetros con la niña pequeña. ¿Sería posible cambiar la cita para la tarde, o quizá para otro día de la próxima semana? También necesitamos saber si hay que traer los papeles del seguro y las recetas de las medicinas que toma ahora, porque algunas las dejamos en casa de mi madre.",
  },
  en: {
    short: "Where is the pharmacy?",
    more: "I need something for a cough.",
    misheard: "Where is the harmony?",
    times: "My appointment is at 8:45, on May 14. It costs 1,250.50 euros.",
    answer: "It is across the street, next to the bank.",
    long: "Good afternoon. My sister has an appointment with the doctor on Thursday morning, but the nine o'clock bus no longer comes down our street and we would have to walk almost two kilometers with the little girl. Would it be possible to move the appointment to the afternoon, or perhaps to another day next week? We also need to know whether to bring the insurance papers and the prescriptions for the medicines she takes now, because we left some of them at my mother's house.",
    longWord: "Otorhinolaryngologist-recommended",
  },
  ar: {
    short: "أين الصيدلية؟",
    times: "موعدي الساعة الثامنة إلا ربعًا، يوم ١٤ مايو.",
    answer: "إنها في الجهة المقابلة من الشارع، بجانب البنك.",
    long: "مساء الخير. لدى أختي موعد مع الطبيبة صباح يوم الخميس، لكن حافلة الساعة التاسعة لم تعد تمر في شارعنا، وسنضطر إلى المشي نحو كيلومترين مع الطفلة الصغيرة. هل يمكن نقل الموعد إلى فترة بعد الظهر، أو ربما إلى يوم آخر من الأسبوع القادم؟ ونريد أن نعرف أيضا هل نحضر أوراق التأمين ووصفات الأدوية التي تتناولها الآن، لأننا تركنا بعضها في بيت أمي.",
  },
};

/** What the stand-in translator answers. */
export const translations = new Map([
  [said.es.short, said.en.short],
  [said.es.long, said.en.long],
  [said.es.more, said.en.more],
  [said.es.misheard, said.en.misheard],
  [`${said.es.short} ${said.es.more}`, `${said.en.short} ${said.en.more}`],
  [said.ar.short, said.en.short],
  [said.en.answer, said.ar.answer],
]);

export const allSaid = Object.values(said).flatMap((sentences) => Object.values(sentences));
