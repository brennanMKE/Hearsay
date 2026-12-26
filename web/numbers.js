// Finds the numbers and times in a sentence, so that both people can check them.
// It only says where they are, and never changes a letter.
//
// Times in words are not turned into digits. "Half eight" is 7:30 or 8:30, and a
// digit on the screen would hide what was really heard. The server does it for
// the model where it is sure (KeepTimes), so a translation often has digits.
//
// Nobody who speaks these languages has checked the lists. A word too many or
// too few in bold changes nothing that is said.

/**
 * How each language writes numbers in words:
 *   sure   always a number
 *   maybe  often something else, such as an article: "one", Italian "sei", which
 *          is also "you are". Counts beside a number or a part, or after a cue
 *   parts  of a time, such as "half". Counts beside a number
 *   links  may stand between them, such as "quarter TO nine"
 *   leads  belong to the number after them: Russian "без" is "before"
 *   cues   make a number of the next word: "AT one"
 *   made   a pattern for numbers written as one word
 */
const spaced = {
  en: {
    sure: `zero two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen
      twenty thirty forty fifty sixty seventy eighty ninety hundred thousand million billion dozen noon midnight
      third fourth fifth sixth seventh eighth ninth tenth eleventh twelfth thirteenth fourteenth fifteenth sixteenth seventeenth eighteenth nineteenth twentieth thirtieth`,
    maybe: "one first second", parts: "half quarter o'clock", links: "and a to past after till til before of oh", cues: "at until till",
  },
  es: {
    sure: `cero dos tres cuatro cinco seis siete ocho nueve diez once doce trece catorce quince dieciséis dieciseis diecisiete dieciocho diecinueve
      veinte veintiuno veintiún veintiuna veintidós veintidos veintitrés veintitres veinticuatro veinticinco veintiséis veintiseis veintisiete veintiocho veintinueve
      treinta cuarenta cincuenta sesenta setenta ochenta noventa cien ciento doscientos doscientas trescientos trescientas cuatrocientos cuatrocientas
      quinientos quinientas seiscientos seiscientas setecientos setecientas ochocientos ochocientas novecientos novecientas mil millón millones mediodía medianoche`,
    maybe: "un uno una primero", parts: "media cuarto cuartos hora horas", links: "y menos para las la", cues: "la",
  },
  pt: {
    sure: `zero dois duas três tres quatro cinco seis sete oito nove dez onze doze treze quatorze catorze quinze dezesseis dezasseis dezessete dezassete dezoito dezenove dezanove
      vinte trinta quarenta cinquenta sessenta setenta oitenta noventa cem cento duzentos duzentas trezentos trezentas quatrocentos quatrocentas quinhentos quinhentas
      seiscentos seiscentas setecentos setecentas oitocentos oitocentas novecentos novecentas mil milhão milhões`,
    maybe: "um uma primeiro", parts: "meia meio quarto quartos hora horas", links: "e menos para a as à às", cues: "à",
  },
  fr: {
    sure: `zéro deux trois quatre cinq six sept huit dix onze douze treize quatorze quinze seize vingt vingts trente quarante cinquante soixante
      septante huitante nonante cent cents mille million millions midi minuit`,
    maybe: "un une neuf premier", parts: "demi demie quart quarts heure heures h", links: "et moins le", apart: true,
  },
  it: {
    sure: "mezzogiorno mezzanotte dieci undici dodici tredici quattordici quindici sedici diciassette diciotto diciannove milione milioni",
    maybe: "un uno una sei primo", parts: "mezza mezzo quarto quarti ora ore", links: "e meno alle", cues: "alle dalle le ore", apart: true,
    made: /^(?:vent[iu]?|trenta?|quaranta?|cinquanta?|sessanta?|settanta?|ottanta?|novanta?|cento?|mille|mila|zero|uno?|due|tr[eé]|quattro|cinque|sei|sette|otto|nove|dieci)+$/,
  },
  de: {
    sure: "mitternacht", maybe: "ein eine einen einem einer erste ersten", parts: "halb viertel dreiviertel uhr", links: "und vor nach auf",
    made: /^(?:null|eins?|zwei|zwo|drei|drit|vier|fünf|sechs?|sieben|sieb|acht|neun|zehn|elf|zwölf|zwanzig|drei(?:ß|ss)ig|vierzig|fünfzig|hundert|tausend|und|zig|halb)+(?:s?te[nrms]?)?$/,
  },
  cs: {
    sure: `nula dva dvě dvou dvěma tři tří třech třem čtyři čtyř čtyřech pět pěti šest šesti sedm sedmi osm osmi devět devíti deset deseti
      jedenáct jedenácti dvanáct dvanácti třináct třinácti čtrnáct čtrnácti patnáct patnácti šestnáct šestnácti sedmnáct sedmnácti osmnáct osmnácti devatenáct devatenácti
      dvacet dvaceti třicet třiceti čtyřicet čtyřiceti padesát padesáti šedesát sedmdesát osmdesát devadesát sto stě set tisíc tisíce milion miliony poledne půlnoc`,
    maybe: "jeden jedna jedno jednu jedné druhé druhou třetí čtvrté čtvrtou páté pátou šesté šestou sedmé sedmou osmé osmou deváté devátou desáté desátou jedenácté jedenáctou dvanácté dvanáctou",
    parts: "půl čtvrt čtvrtě čtvrti hodina hodinu hodiny hodin", links: "na a minut minuty minutu", leads: "za",
    made: /^(?:jed(?:na|en)|dva|tři|čtyři|pět|šest|sedm|osm|devět)a(?:dvacet|třicet|čtyřicet|padesát|šedesát|sedmdesát|osmdesát|devadesát)i?$/,
  },
  ru: {
    sure: `ноль два две двух двум три трёх трех трём трем четыре четырёх четырех пять пяти шесть шести семь семи восемь восьми девять девяти десять десяти
      одиннадцать одиннадцати двенадцать двенадцати тринадцать тринадцати четырнадцать четырнадцати пятнадцать пятнадцати шестнадцать шестнадцати
      семнадцать семнадцати восемнадцать восемнадцати девятнадцать девятнадцати двадцать двадцати тридцать тридцати сорок сорока пятьдесят пятидесяти
      шестьдесят семьдесят восемьдесят девяносто сто ста двести триста четыреста пятьсот шестьсот семьсот восемьсот девятьсот тысяча тысячу тысячи тысяч миллион миллиона миллионов
      полдень полночь полтора полторы`,
    maybe: `один одна одно одну одного одной первого второго третьего четвёртого четвертого пятого шестого седьмого восьмого девятого десятого одиннадцатого двенадцатого`,
    parts: "четверть четверти половина половину половине половины половиной час часа часов", links: "с и минут минуты минуту", leads: "без",
    made: /^пол(?:первого|второго|третьего|четв[её]ртого|пятого|шестого|седьмого|восьмого|девятого|десятого|одиннадцатого|двенадцатого)$/,
  },
  uk: {
    sure: `нуль два дві двох три трьох чотири чотирьох п'ять п'яти шість шести сім семи вісім восьми дев'ять дев'яти десять десяти одинадцять дванадцять тринадцять чотирнадцять
      п'ятнадцять шістнадцять сімнадцять вісімнадцять дев'ятнадцять двадцять тридцять сорок п'ятдесят шістдесят сімдесят вісімдесят дев'яносто сто двісті триста чотириста п'ятсот
      шістсот сімсот вісімсот дев'ятсот тисяча тисячу тисячі тисяч мільйон мільйони мільйонів опівдні опівночі півтора півтори`,
    maybe: "один одна одну одне одного однієї " + ["перш", "друг", "четверт", "п'ят", "шост", "сьом", "восьм", "дев'ят", "десят", "одинадцят", "дванадцят"]
      .flatMap((hour) => ["а", "ої", "у", "ій"].map((end) => hour + end)).join(" ") + " третя третьої третю третій",
    parts: "чверть чверті пів половина половиною година години годину годин", links: "на по до з за і та хвилин хвилини хвилину", leads: "за без", cues: "о об",
  },
  ar: {
    sure: `صفر ثلاثة ثلاث تلاتة أربعة أربع خمسة خمس ستة سبعة سبع ثمانية ثماني ثمان تمانية تسعة تسع عشرة عشر عشرين عشرون ثلاثين ثلاثون أربعين أربعون خمسين خمسون
      ستين ستون سبعين سبعون ثمانين ثمانون تسعين تسعون مئة مائة مئتين مائتين مئتان ألف ألفين آلاف مليون ملايين ثالثة رابعة خامسة سادسة سابعة ثامنة تاسعة عاشرة`,
    maybe: "واحد واحدة وحدة أحد إحدى حادية ثانية اثنين اثنان اثنا اثني ثنتين اثنتين اثنتا ست", parts: "ساعة نصف نص ربع ربعا ثلث ثلثا", links: "إلا",
    // Without vowel marks and the ways to write alif, and with "and", "at" and "the" in front.
    plain: (word) => word.replace(/[\u064b-\u0652\u0670\u0640]/g, "").replace(/[أإآ]/g, "ا"),
    front: /^[وف]?[بلك]?(?:ال|لل)?/,
  },
  fa: {
    sure: `صفر دو سه چهار پنج شش هفت هشت یازده دوازده سیزده چهارده پانزده شانزده هفده هجده هیجده نوزده بیست سی چهل پنجاه شصت هفتاد هشتاد نود
      صد دویست سیصد چهارصد پانصد ششصد هفتصد هشتصد نهصد هزار میلیون`,
    maybe: "یک نه ده", parts: "نیم ربع ساعت دقیقه", links: "و به", // نه is also "no"
    plain: (word) => word.replace(/ي/g, "ی").replace(/ك/g, "ک"),
  },
  hi: {
    sure: `शून्य तीन चार पाँच छह छः छे सात आठ नौ दस ग्यारह बारह तेरह चौदह पंद्रह पन्द्रह सोलह सत्रह अठारह अट्ठारह उन्नीस बीस इक्कीस बाईस बाइस तेईस तेइस चौबीस पच्चीस छब्बीस
      सत्ताईस सत्ताइस अट्ठाईस अठ्ठाईस अट्ठाइस उनतीस उन्तीस तीस इकतीस इकत्तीस बत्तीस तैंतीस चौंतीस पैंतीस छत्तीस सैंतीस अड़तीस उनतालीस चालीस इकतालीस बयालीस तैंतालीस तैतालीस
      चौवालीस चवालीस पैंतालीस छियालीस सैंतालीस अड़तालीस उनचास पचास इक्यावन बावन तिरपन तिरेपन चौवन पचपन छप्पन सत्तावन अट्ठावन अठ्ठावन उनसठ साठ इकसठ बासठ तिरसठ तिरेसठ
      चौंसठ चौसठ पैंसठ छियासठ सड़सठ अड़सठ उनहत्तर सत्तर इकहत्तर बहत्तर तिहत्तर चौहत्तर पचहत्तर छिहत्तर सतहत्तर अठहत्तर उन्यासी उनासी अस्सी इक्यासी बयासी तिरासी चौरासी पचासी
      छियासी सत्तासी अट्ठासी अठासी नवासी नब्बे इक्यानवे बानवे तिरानवे चौरानवे पचानवे पंचानवे छियानवे सत्तानवे अट्ठानवे अठानवे निन्यानवे सौ हज़ार लाख करोड़ डेढ़ ढाई`,
    maybe: "एक दो", parts: "साढ़े सवा पौने बजे बजकर बजने घंटा घंटे", links: "में", // दो is also "give"
    plain: (word) => word.normalize("NFD").replace(/\u093c/g, "").replace(/ँ/g, "ं"),
  },
};

const han = "[\\p{Nd}零〇一二两兩三四五六七八九十百千万萬亿億]", native = "열?(?:한|두|세|네)|(?:열|스물|서른|마흔|쉰)?(?:다섯|여섯|일곱|여덟|아홉)|열|스물|스무|서른|마흔|쉰";
const sino = "[\\p{Nd}영공일이삼사오육륙칠팔구십백천만억]";
/** These two are written without spaces around a number, so a pattern finds it. */
const joined = {
  // Not 一点, 十分, 千万 and 万一, which are mostly "a little", "very", "do" and "if".
  zh: `差${han}+[分刻][钟鐘]?${han}+[点點]半?|${han}+[点點](?:差?${han}+[分刻]?[钟鐘]?|[过過]${han}+[分刻]|半|[钟鐘整])`
    + `|(?!十分(?![钟鐘])|千[万萬](?![元块塊人])|[万萬]一|一[点點个個位次天些])${han}+(?:[点點刻号號月日块塊元岁歲个個位片粒天年次楼樓层層]|分[钟鐘]?|小[时時]|毫克|公斤|公里)`
    + `|(?!千[万萬]|[万萬]一|十分|一一)${han}{2,}`,
  // Not 오십시오, "please come", and 만일, "if".
  ko: `(?<!\\p{L})(?:(?!한번)(?:${native})\\s?(?:시간|시(?:\\s?반)?|개|명|분|번|살|달|병|알|잔|장|마리)|(?!만일|이\\s|일\\s)${sino}+\\s?(?:시간|시(?!오)(?:\\s?반)?|분|초|월|일|년|원|층|호|번|도|주|개월|킬로|그램|밀리|퍼센트)`
    + `|(?:열|스물|서른|마흔|쉰)?(?:다섯|여섯|일곱|여덟|아홉))`,
};

// Such as 8:45, 1,250.50, 5/14, 8h45, ٨:٤٥, €20 and 20 %.
const digits = String.raw`(?:[$€£¥₩₹]\s?)?(?:\p{Nd}+(?:[.,:٫٬/'’hH]\p{Nd}+)*[¼½¾]?|[¼½¾])(?:\s?[%٪‰€]|°)?`;
const halfOfDay = String.raw`(?:\s?[ap]\.?\s?m(?!\p{L})\.?)?`; // elsewhere "am" is a word

const known = new Map();
function rulesFor(language) {
  if (known.has(language)) return known.get(language);
  const inDigits = digits + (["en", "es"].includes(language) ? halfOfDay : "");
  const list = spaced[language];
  const plain = (word) => (list.plain ?? String)(word.toLowerCase().replace(/[’ʼ]/g, "'"));
  const kinds = new Map();
  for (const kind of ["cues", "leads", "links", "parts", "maybe", "sure"]) {
    for (const word of list?.[kind]?.split(/\s+/) ?? []) kinds.set(plain(word), {...kinds.get(plain(word)), [kind]: true});
  }
  const letters = String.raw`[\p{L}\p{M}]+`;
  const rules = {
    pattern: new RegExp(joined[language] ? `${joined[language]}|${inDigits}` : `(${inDigits})|${letters}${list?.apart ? "" : `(?:['’ʼ]${letters})*`}`, "giu"),
    kindOf(word) {
      const bare = plain(word);
      const kind = kinds.get(bare) ?? (list.front && kinds.get(bare.replace(list.front, "")));
      return kind ?? (list.made?.test(bare) ? {sure: true} : {});
    },
  };
  known.set(language, rules);
  return rules;
}

/** Where the numbers are, as [start, end], in order. */
function find(text, language) {
  const {pattern, kindOf} = rulesFor(language);
  if (joined[language]) return [...text.matchAll(pattern)].map(({0: found, index}) => [index, index + found.length]);
  const words = [...text.matchAll(pattern)].map(({0: found, 1: number, index}) => ({
    start: index, end: index + found.length, kind: number ? {sure: true} : spaced[language] ? kindOf(found) : {},
  }));
  const beside = (i) => i > 0 && i < words.length && /^[\s\-‐‑\u200c]*$/.test(text.slice(words[i - 1].end, words[i].start));
  const counts = ({kind}) => kind.sure || kind.maybe || kind.parts;
  const found = [];
  for (let i = 0; i < words.length; i++) {
    if (!counts(words[i])) continue;
    const first = i, run = [words[i]];
    for (let next = i + 1; beside(next) && next - i <= 3; next++) { // at most two links
      if (counts(words[next])) run.push(words[i = next]);
      else if (!words[next].kind.links) break;
    }
    const has = (kind) => run.some((word) => word.kind[kind]);
    const cued = beside(first) && words[first - 1].kind.cues && words[first].kind.maybe;
    if (!has("sure") && !(has("maybe") && has("parts")) && !cued) continue;
    const led = beside(first) && words[first - 1].kind.leads;
    found.push([words[first - (led ? 1 : 0)].start, words[i].end]);
  }
  return found;
}

/** Cuts a text into {text, number}. Together they are the same text. */
export function numbersIn(text, language) {
  const pieces = [];
  let at = 0;
  const cut = (end, number) => { if (end > at) pieces.push({text: text.slice(at, end), number}); at = Math.max(at, end); };
  for (const [start, end] of find(text, language)) {
    cut(start, false);
    cut(end, true);
  }
  cut(text.length, false);
  return pieces;
}
