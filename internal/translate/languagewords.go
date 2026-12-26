package translate

import "strings"

// commonWords are short, frequent words of the languages that share an
// alphabet. Only words that the languages don't share tell them apart, so a
// word that is right in several languages must be listed in each of them: a
// missing one causes false alarms. That includes loan words such as "ciao".
// Arabic and Persian are written as fold leaves them.
var commonWords = map[string]map[string]bool{
	"cs": wordSet(`a i o u v s z k se si je jsem jsi jsme jste jsou být byl byla bylo byli bude budu budou budete budeme
		bych bychom byste by aby že co kdo kde kdy jak proč který která které to ten ta ty tu toto tento tato toho tom
		tomu této těch těmi já on ona ono my vy oni mě mi mně mnou ti tě tebe vám vás vámi nám nás mu ho ji jí jim jeho její
		jejich můj moje má mé mého mou vaše váš vaši svůj svou své na do od po pro při za ze ve ke ku nad pod před
		mezi bez než nebo ale ani ne není nejsem nejsou nemám nemáte nemohu nemůžu nevím vím ano prosím děkuji děkuju díky
		dobrý dobrá dobré dobře den ráno večer ahoj promiňte omlouvám tady tam teď dnes zítra včera už ještě jen
		jenom také taky velmi moc víc více hodně trochu všechno vše všichni něco nic nikdy vždy můžete můžu mohu může
		můžeme mohl mohla musíte musím musí musíme chci chcete chce chtěl chtěla mám máte máme mají mít potřebuji potřebuju
		potřebujete jít jdu jděte jede jeden jedna jednu dva dvě tři čtyři pět šest sedm osm devět deset hodin
		hodiny hodinu hodina minut minuty dní dny týden kolik když až tak takže pan paní dolů kvůli jestli protože
		kam odkud řekněte potom hned zase tohle no pardon ok super ciao sorry e plus minus`),
	"de": wordSet(`der die das den dem des ein eine einen einem einer eines und oder aber wenn nicht kein keine keinen ist
		sind war waren sein seine seinen haben hat habe hatte hast ich du er sie es wir ihr mich mir dich dir sich ihn ihm ihnen
		uns mein meine meinen meiner meinem dein deine unser unsere ihre ihren ihrem ihrer zu zum zur in im an am
		auf aus bei beim mit nach von vom vor für über unter um bis durch gegen ohne seit was wo wann wer wie warum
		wohin welche welcher welches hier da dort heute morgen gestern jetzt dann noch schon nur auch sehr mehr viel viele
		etwas nichts alle alles ja nein bitte danke guten gute tag abend hallo entschuldigung kann können könnten
		könnte kannst muss müssen soll sollte sollen will wollen möchte möchten darf dürfen wird werden wurde
		wäre bin bist geht gehen kommt kommen komme nehmen nimmt sagen gibt geben macht machen brauche brauchen weiß uhr
		tage tagen stunde stunden minuten woche eins zwei drei vier fünf sechs sieben acht neun zehn mal wieder
		immer nie gut dass weil so als also doch man dieser diese dieses diesen zurück rechts links herr frau
		plus per pro minus pardon ok okay super ciao sorry tschüss ganz denn ob mai verso par note`),
	"en": wordSet(`the a an and or but if of to in on at for with without from by is are was were be been being am do does did
		done have has had not no yes i you he she it we they me him her us them my your his our their its this that these
		those what where when who how why which there here can could will would should must may might please
		thank thanks hello goodbye sorry good morning evening night need needs want wants know think go goes going
		come comes coming take takes get give tell say says said see look help now then today tomorrow yesterday very more
		much many some any all every each one two three four five six seven eight nine ten day days week hour hours
		minute minutes time about before after again than so as up out down back just like into over only also
		too still already never always something anything everything nothing i'm i've i'll i'd you're you've
		you'll he's she's it's we're we've we'll they're don't doesn't didn't isn't aren't wasn't can't couldn't
		won't wouldn't shouldn't haven't hasn't that's what's where's there's let's let left right
		since until because while between mr mrs per pro plus minus con sin son once den die war hat man tag
		pour comment car main pain dove dare mine sale note prime sole pod ale bien piano pardon solo mal
		ciao ok okay super type date table non links bin fare due pan sea cent mai verso par sur`),
	"es": wordSet(`¿ el la los las un una uno unos unas de del a al en con por para sin sobre entre hasta desde y e o u pero si sí
		no que qué quién quien cómo como cuándo cuando dónde donde cuánto cuánta cuántos cuántas cuál cual porque
		es son soy eres somos está están estoy estamos estaba era fue ser estar sea he ha han hemos has había hay haber tengo tiene
		tienes tienen tenemos tener yo tú usted ustedes él ella ellos ellas nosotros me te se lo le les nos mí mi mis tu
		tus su sus mío nuestro nuestra este esta esto estos estas ese esa eso aquel aquella aquí ahí allí allá hoy mañana ayer
		ahora luego después antes ya todavía también solo sólo siempre nunca muy mucho mucha muchos muchas poco más mas
		menos todo todos toda todas nada algo alguien puede puedo puedes podemos pueden podría debe debo quiero quiere
		quieres quisiera hace hacer voy va vamos van ir tome tomar toma decir dice dígame necesito necesita gracias favor buenos
		buenas buen bueno buena días día noches noche tarde hola perdón disculpe adiós bien hora horas minutos semana
		mes dos tres cuatro cinco seis siete ocho nueve diez vez veces cada mal otra otro qual sur per plus
		ok super ciao señor señora años pues así casa come sale son para nota pro par próxima pelo pan estás num minus`),
	"fr": wordSet(`le la les un une des du de d' l' j' c' n' s' m' t' qu' au aux à en dans sur sous avec sans pour par chez
		entre vers depuis et ou où mais donc si non oui ne pas plus moins que qui quoi quel quelle quels quelles
		quand comment combien comme pourquoi parce est sont suis es sommes êtes était être ai as a avons avez ont avoir je tu il
		elle on nous vous ils elles me te se lui leur leurs y mon ma mes ton ta tes son sa ses notre nos votre vos
		ce cet cette ces ça cela ceci ici là aujourd'hui demain hier maintenant puis après avant encore déjà
		toujours jamais aussi très trop peu beaucoup bien bon bonne mal tout toute tous toutes rien quelque quelqu'un
		peut peux pouvez pouvons pourriez puis-je veux voulez voudrais voudrait dois doit devez faut fait faire faites
		vais va allez allons aller prendre prenez dire dites merci bonjour bonsoir pardon plaît désolé heure heures jour
		jours semaine minutes minute matin soir nuit deux trois quatre cinq six sept huit neuf dix fois chaque
		une autre an ans per pro minus tu type date six table ok super ciao monsieur madame or car but en main pain son
		cent six rue quai besoin note mis onde mai verso bons ci`),
	"it": wordSet(`il lo la i gli le l' un uno una un' di a da in con su per tra fra del dello della dei degli delle dell' al allo
		alla ai agli alle all' dal dalla dai dalle dall' nel nella nei nelle nell' sul sullo sulla sulle sull' e ed o ma se
		che chi cosa dove dov' quando come perché quanto quanta quanti quante quale quali è sono sei siamo siete era
		erano essere ho hai ha abbiamo avete hanno avere non sì no io tu lui lei noi voi loro mi ti ci vi si ne me te
		mio mia miei mie tuo tua suo sua suoi sue nostro nostra vostro vostra questo questa questi queste quest' quello quella
		quell' qui qua lì là c' d' s' m' t' oggi domani ieri adesso ora poi dopo prima già ancora anche solo sempre mai
		molto molta molti poco più meno troppo tutto tutti tutta tutte niente nulla qualcosa posso può puoi possiamo
		potete potrebbe devo deve devi dobbiamo dovete vorrei voglio vuole vuoi fa fare fatto faccia va vado vada andare andiamo
		prendere prenda prendete dire dice dirmi sto sta stai stanno grazie prego buongiorno buonasera ciao scusi
		scusa bene buona buono buon ore giorno giorni minuti settimana due tre quattro cinque sette otto nove dieci
		volta volte ogni tanto tanta preciso ano quel quelle ok super pro plus sale note prime sole casa vai favore
		senza bisogno verso nota tag piano par onde minus pan od`),
	"pt": wordSet(`o a os as um uma uns umas de do da dos das em no na nos nas num numa nesta neste nessa com por pelo pela para pra
		sem sobre entre até desde e ou mas se sim não que quê quem como quando onde quanto quanta quantos quantas qual porque é são
		sou somos está estão estou estamos era foi ser estar seja ter tenho tem têm temos há eu tu você vocês ele ela eles elas nós
		me te lhe mim meu minha meus minhas teu tua seu sua seus suas dele dela nosso nossa este esta isto esse essa isso aquele
		aquela aqui aí ali lá hoje amanhã ontem agora depois antes já ainda também só sempre nunca muito muita muitos
		muitas pouco mais menos tudo todo todos toda todas nada algo alguém pode posso podemos podem poderia deve devo
		quero quer queria gostaria faz fazer vou vai vamos vão ir tome tomar toma dizer disse diga preciso precisa obrigado
		obrigada favor bom boa bons boas dia dias noite tarde manhã olá desculpe tchau bem hora horas minutos semana
		dois duas três quatro cinco seis sete oito nove dez vez vezes cada mal ao aos à às outra outro ano anos
		ok super pro sei senhor senhora então assim casa come dos solo tanto ora próxima per nota estas sono tom sul par plus minus`),
	"ru": wordSet(`и в во не на я он она оно они мы вы ты что как это этот эта эти этой этого то та те тот того тому так но а
		или если из за по к ко у от до для о об с со без при под над перед же бы ли б ж был была было были быть будет
		буду будут будете есть нет ни да мне меня мной вам вас вами нас нам его ему её ее ей их им мой моя моё мое мои моего
		моей ваш ваша ваше ваши вашего свой который которая которые где когда кто почему сколько куда откуда здесь там
		тут сейчас сегодня завтра вчера потом уже уж ещё еще только тоже также очень больше меньше много мало
		всё все всех ничего можно нельзя нужно надо может могу можете можем хочу хотите хотел хотела
		должен должна должны пожалуйста спасибо здравствуйте привет извините простите добрый доброе день дня утро
		вечер хорошо плохо пока идти иду идите говорите говорить скажите сказать пить раз раза два две три четыре
		пять шесть семь восемь девять десять час часа часов минут минуты дней неделю неделя неделе теперь после чем
		чтобы потому через тебе тебя себе один одна одну ок й той мною ми собой`),
	"uk": wordSet(`і й та в у не на я він вона воно вони ми ви ти що як це цей ця ці цю цієї цього то те той того тому так але
		а або чи якщо із з зі за по до від для о об при під над перед без же ж б би був була було були бути буде буду
		будуть будете є немає нема ні мені мене мною вам вас вами нас нам його йому її їй їх їм мій моя моє мої мого
		моєї ваш ваша ваше ваші вашого свій який яка яке які де коли хто чому скільки куди звідки тут там зараз сьогодні
		завтра вчора потім вже уже ще тільки лише теж також дуже більше менше багато мало все всі усе усі нічого щось
		можна треба потрібно може можу можете можемо хочу хочете хотів хотіла повинен повинна повинні ласка
		дякую добрий доброго день дня ранку вечір вітаю привіт вибачте пробачте добре погано поки йти йду ідіть кажете
		скажіть сказати говорити пити раз рази двічі два дві три чотири п'ять шість сім вісім дев'ять десять година години
		годин годину хвилин хвилини днів тиждень тижня після ніж щоб бо через тобі тебе собі один одна одну чого всього ок да ага час себе говорить мати має`),
	"ar": wordSet(`فی من الی عن مع هذا هذه ذلک تلک التی الذی انا انت هو هی نحن هم کان کانت یکون لا ما لم لن لیس
		نعم هل این متی کیف کم ماذا لماذا او و ثم لکن اذا ان انه انها قد کل بعد قبل عند عندی عندک عندها عنده لدی لدیک
		لدیکم لدینا یمکن یمکنک یمکننی ارید ترید احتاج تحتاج یجب شکرا عفوا مرحبا صباح مساء الخیر اسف الیوم غدا امس الان هنا هناک
		جدا کثیرا قلیلا مره مرات مرتین ساعه ساعات دقیقه دقائق یوم ایام اسبوع واحد واحده اثنان ثلاثه ثلاث اربعه
		اربع خمسه خمس سته ست سبعه سبع ثمانیه تسعه عشره عشر بین حتی فقط غیر ایضا بعض الله فضلک سمحت سلام السلام
		علیکم لی لک له لها لنا یا ای به بها منذ عندما لان لیست هذان حیث شیء دون بدون کی اما ولی نحو سوف خلال ابنتی
		ابنی علی ام ظهر شده شد بار کرد لازم مریض لطفا ممنون مرسی برو سال شب همه`),
	"fa": wordSet(`را به از که این ان با برای در تا یا و است هست هستم هستید هستند نیست نیستم بود بودم بودند شد شده شود
		می نمی هم من تو او ما شما انها ایشان ام اید ای اند هر یک دو سه چهار پنج شش هفت هشت نه ده بار روز روزها
		روزی شب صبح ظهر فردا دیروز امروز امشب الان حالا اینجا انجا کجا کجاست کی چه چی چیز چیزی چرا چطور چقدر چند خیلی کمی
		بیشتر کمتر کم همه هیچ اگر اما ولی پس باید نباید خواهم خواهید کنید کنم کند کنیم کرد کردم کردن کرده دارم
		دارید دارد داریم داشت ندارم ندارید ندارد بخورید بگویید لطفا ممنون متشکرم مرسی سلام بله خوب خوبی ببخشید خداحافظ
		ساعت دقیقه هفته ماه سال پیش بعد قبل دیگر هنوز فقط شاید توانم توانید توانیم توانید بروید بیایید بیا برو صباح
		کل واحد بین حتی غیر بعض الله ایام جدا انه ایضا لا علی بدون یوم تر شنبه دهید بدهید نکنید لازم مریض هل کیف لیست ساعات خلال قد ست الی نحو مره کان لی له فی دون مرات دقائق اسف واحده علیکم السلام مرحبا`),
}

// clearWords are answers that are never a name or a loan word, so one alone is
// enough to know the language, unless the other language lists it too.
var clearWords = map[string]map[string]bool{
	"cs": wordSet("děkuji děkuju prosím ahoj dobře promiňte zítra dnes včera"),
	"de": wordSet("danke bitte nein hallo entschuldigung heute gestern"),
	"en": wordSet("yes hello thanks please goodbye yesterday tomorrow today"),
	"es": wordSet("gracias hola perdón sí hoy ayer ahora también aquí"),
	"fr": wordSet("oui merci bonjour bonsoir demain aujourd'hui maintenant"),
	"it": wordSet("grazie prego buongiorno buonasera sì scusi domani oggi adesso"),
	"pt": wordSet("obrigado obrigada olá não desculpe amanhã hoje ontem agora"),
	"ru": wordSet("спасибо пожалуйста здравствуйте привет нет извините сегодня хорошо сейчас"),
	"uk": wordSet("дякую добре ні привіт вибачте сьогодні зараз"),
	"ar": wordSet("نعم شکرا مرحبا غدا عفوا الیوم"),
	"fa": wordSet("بله متشکرم فردا امروز ببخشید"),
}

// nameParts are common words that are also part of names, such as "El Paso",
// "Rio de Janeiro" and "The New York Times".
var nameParts = wordSet(`a al am and at da das de dei del della delle den der des di die do dos du e el en et for i il im in
	la las le les lo los of on san the to und van von y zum l' d' dell' all' aux au`)

func wordSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

// ownLetters are the letters beyond the shared ones that each language uses.
// A letter that the target lacks and another language has speaks for the other.
var ownLetters = map[string]string{
	"cs": "áčďéěíňóřšťúůýž", "de": "äöüß", "en": "", "es": "áéíñóúü", "fr": "àâæçéèêëîïôœùûüÿ",
	"it": "àèéìîòù", "pt": "áâãàçéêíóôõú",
	"ru": "ёъыэ", "uk": "ґєії",
	"ar": "ةإأ", "fa": "پچژگ",
}
