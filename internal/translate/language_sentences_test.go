package translate

// Made-up sentences, one language per entry. The words in languagewords.go
// were chosen with tunedSentences in view. heldBackSentences were written at
// the same time and kept out of that, so they show how the check does on text
// it has not seen. Don't fix a held-back miss by adding its words: move the
// sentence to the tuned list first, and write a new one.
var tunedSentences = map[string][]string{
	"ar": {
		"أين تشعر بالألم؟", "أحتاج إلى رؤية طبيب اليوم.", "ستغادر الحافلة بعد عشر دقائق.",
		"هل يمكنك التحدث ببطء من فضلك؟", "أنا لا أفهم ما تقوله.", "كم سعر هذا؟",
		"ابنتي تعاني من حساسية المكسرات.", "تناول قرصاً واحداً مرتين في اليوم بعد الأكل.",
		"نحن ننتظر هنا منذ ساعتين.", "امشِ إلى الأمام ثم انعطف يساراً عند الإشارة.",
		"فقدت جواز سفري في القطار.", "المتجر مغلق يوم الأحد لكنه مفتوح يوم السبت.",
		"هل لديكم غرفة لثلاث ليالٍ؟", "سيعود غداً صباحاً ومعه الأوراق.",
	},
	"cs": {
		"Kde vás to bolí?", "Potřebuji dnes navštívit lékaře.", "Autobus odjíždí za deset minut.",
		"Mohl byste mluvit pomaleji, prosím?", "Nerozumím tomu, co říkáte.", "Kolik to stojí?",
		"Moje dcera má alergii na ořechy.", "Berte jednu tabletu dvakrát denně po jídle.",
		"Čekáme tady už dvě hodiny.", "Jděte rovně a na semaforu zahněte doleva.",
		"Ztratil jsem pas ve vlaku.", "Obchod má v neděli zavřeno, ale v sobotu je otevřený.",
		"Máte pokoj na tři noci?", "Vrátí se zítra ráno i s těmi papíry.",
	},
	"de": {
		"Wo tut es Ihnen weh?", "Ich muss heute zu einem Arzt.", "Der Bus fährt in zehn Minuten ab.",
		"Könnten Sie bitte langsamer sprechen?", "Ich verstehe nicht, was Sie sagen.", "Wie viel kostet das?",
		"Meine Tochter ist allergisch gegen Nüsse.", "Nehmen Sie zweimal täglich eine Tablette nach dem Essen.",
		"Wir warten hier schon seit zwei Stunden.", "Gehen Sie geradeaus und an der Ampel links.",
		"Ich habe meinen Pass im Zug verloren.", "Der Laden ist sonntags geschlossen, aber samstags offen.",
		"Haben Sie ein Zimmer für drei Nächte?", "Er kommt morgen früh mit den Papieren zurück.",
	},
	"en": {
		"Where does it hurt?", "I need to see a doctor today.", "The bus leaves in ten minutes.",
		"Could you speak more slowly, please?", "I don't understand what you're saying.", "How much does this cost?",
		"My daughter is allergic to nuts.", "Take one tablet twice a day after meals.",
		"We've been waiting here for two hours.", "Go straight and turn left at the lights.",
		"I lost my passport on the train.", "The shop is closed on Sundays but open on Saturday.",
		"Do you have a room for three nights?", "He is coming back tomorrow morning with the papers.",
	},
	"es": {
		"¿Dónde le duele?", "Necesito ver a un médico hoy.", "El autobús sale en diez minutos.",
		"¿Podría hablar más despacio, por favor?", "No entiendo lo que dice.", "¿Cuánto cuesta esto?",
		"Mi hija es alérgica a los frutos secos.", "Tome una pastilla dos veces al día después de comer.",
		"Llevamos dos horas esperando aquí.", "Siga recto y gire a la izquierda en el semáforo.",
		"Perdí mi pasaporte en el tren.", "La tienda cierra los domingos, pero abre el sábado.",
		"¿Tiene una habitación para tres noches?", "Vuelve mañana por la mañana con los papeles.",
	},
	"fa": {
		"کجای بدنتان درد می‌کند؟", "امروز باید پیش دکتر بروم.", "اتوبوس ده دقیقه دیگر حرکت می‌کند.",
		"می‌شود لطفاً آهسته‌تر صحبت کنید؟", "نمی‌فهمم چه می‌گویید.", "قیمت این چند است؟",
		"دخترم به آجیل حساسیت دارد.", "روزی دو بار بعد از غذا یک قرص بخورید.",
		"ما دو ساعت است که اینجا منتظریم.", "مستقیم بروید و سر چراغ به چپ بپیچید.",
		"گذرنامه‌ام را در قطار گم کردم.", "مغازه یکشنبه‌ها بسته است ولی شنبه باز است.",
		"برای سه شب اتاق دارید؟", "او فردا صبح با مدارک برمی‌گردد.",
	},
	"fr": {
		"Où avez-vous mal ?", "J'ai besoin de voir un médecin aujourd'hui.", "Le bus part dans dix minutes.",
		"Pourriez-vous parler plus lentement, s'il vous plaît ?", "Je ne comprends pas ce que vous dites.", "Combien ça coûte ?",
		"Ma fille est allergique aux noix.", "Prenez un comprimé deux fois par jour après les repas.",
		"Nous attendons ici depuis deux heures.", "Allez tout droit et tournez à gauche au feu.",
		"J'ai perdu mon passeport dans le train.", "Le magasin est fermé le dimanche mais ouvert le samedi.",
		"Avez-vous une chambre pour trois nuits ?", "Il revient demain matin avec les papiers.",
	},
	"hi": {
		"आपको दर्द कहाँ हो रहा है?", "मुझे आज डॉक्टर को दिखाना है।", "बस दस मिनट में निकलेगी।",
		"क्या आप थोड़ा धीरे बोल सकते हैं?", "यह कितने का है?", "हम यहाँ दो घंटे से इंतज़ार कर रहे हैं।",
	},
	"it": {
		"Dove le fa male?", "Ho bisogno di vedere un medico oggi.", "L'autobus parte tra dieci minuti.",
		"Potrebbe parlare più lentamente, per favore?", "Non capisco quello che dice.", "Quanto costa questo?",
		"Mia figlia è allergica alle noci.", "Prenda una compressa due volte al giorno dopo i pasti.",
		"Aspettiamo qui da due ore.", "Vada dritto e giri a sinistra al semaforo.",
		"Ho perso il passaporto sul treno.", "Il negozio è chiuso la domenica ma aperto il sabato.",
		"Avete una camera per tre notti?", "Torna domani mattina con i documenti.",
	},
	"ko": {
		"어디가 아프세요?", "오늘 의사 선생님을 만나야 해요.", "버스가 십 분 후에 출발해요.",
		"조금 천천히 말씀해 주시겠어요?", "이거 얼마예요?", "우리는 여기서 두 시간째 기다리고 있어요.",
	},
	"pt": {
		"Onde dói?", "Preciso ver um médico hoje.", "O ônibus sai em dez minutos.",
		"Poderia falar mais devagar, por favor?", "Não entendo o que você está dizendo.", "Quanto custa isto?",
		"Minha filha é alérgica a nozes.", "Tome um comprimido duas vezes ao dia depois das refeições.",
		"Estamos esperando aqui há duas horas.", "Siga em frente e vire à esquerda no semáforo.",
		"Perdi meu passaporte no trem.", "A loja fecha aos domingos, mas abre no sábado.",
		"Vocês têm um quarto para três noites?", "Ele volta amanhã de manhã com os papéis.",
	},
	"ru": {
		"Где у вас болит?", "Мне нужно сегодня к врачу.", "Автобус отходит через десять минут.",
		"Не могли бы вы говорить медленнее?", "Я не понимаю, что вы говорите.", "Сколько это стоит?",
		"У моей дочери аллергия на орехи.", "Принимайте по одной таблетке два раза в день после еды.",
		"Мы ждём здесь уже два часа.", "Идите прямо и на светофоре поверните налево.",
		"Я потерял паспорт в поезде.", "Магазин закрыт в воскресенье, но открыт в субботу.",
		"У вас есть номер на три ночи?", "Он вернётся завтра утром с документами.",
	},
	"uk": {
		"Де у вас болить?", "Мені потрібно сьогодні до лікаря.", "Автобус відходить через десять хвилин.",
		"Чи не могли б ви говорити повільніше?", "Я не розумію, що ви кажете.", "Скільки це коштує?",
		"У моєї доньки алергія на горіхи.", "Приймайте по одній таблетці двічі на день після їжі.",
		"Ми чекаємо тут уже дві години.", "Ідіть прямо і на світлофорі поверніть ліворуч.",
		"Я загубив паспорт у поїзді.", "Магазин зачинений у неділю, але відчинений у суботу.",
		"У вас є номер на три ночі?", "Він повернеться завтра вранці з документами.",
	},
	"zh": {
		"你哪里疼？", "我今天需要看医生。", "公共汽车十分钟后开。",
		"请你说慢一点好吗？", "这个多少钱？", "我们在这里等了两个小时。",
	},
}

var heldBackSentences = map[string][]string{
	"ar": {
		"متى تفتح الصيدلية؟", "ابني مصاب بالحمى منذ ليلة أمس.", "وقّع هنا واكتب التاريخ من فضلك.",
		"هل يوجد حمام قريب من هنا؟", "الماء ليس ساخناً.", "أريد قهوة بدون سكر.",
		"لا تقلق، كل شيء سيكون على ما يرام.", "هي تعمل في مستشفى وزوجها سائق.",
		"هل أستطيع الدفع بالبطاقة؟", "المفتاح لا يناسب هذا الباب.",
		"سنزور والديّ الأسبوع القادم.", "كم عمر أطفالك؟",
		"أشعر بألم في صدري عندما أتنفس.", "اتصل بي إذا تغير أي شيء.",
	},
	"cs": {
		"V kolik hodin otevírá lékárna?", "Můj syn má od včerejší noci horečku.", "Podepište se tady a napište datum.",
		"Je tu někde poblíž záchod?", "Voda není teplá.", "Dal bych si kávu bez cukru.",
		"Nebojte se, všechno bude v pořádku.", "Pracuje v nemocnici a její manžel je řidič.",
		"Mohu platit kartou?", "Ten klíč nejde do těchto dveří.",
		"Příští týden jedeme navštívit moje rodiče.", "Kolik let je vašim dětem?",
		"Když se nadechnu, bolí mě na hrudi.", "Zavolejte mi, kdyby se něco změnilo.",
	},
	"de": {
		"Um wie viel Uhr öffnet die Apotheke?", "Mein Sohn hat seit gestern Nacht Fieber.", "Unterschreiben Sie bitte hier und schreiben Sie das Datum dazu.",
		"Gibt es hier in der Nähe eine Toilette?", "Das Wasser ist nicht warm.", "Ich hätte gern einen Kaffee ohne Zucker.",
		"Keine Sorge, alles wird gut.", "Sie arbeitet in einem Krankenhaus und ihr Mann ist Fahrer.",
		"Kann ich mit Karte zahlen?", "Der Schlüssel passt nicht in diese Tür.",
		"Nächste Woche besuchen wir meine Eltern.", "Wie alt sind Ihre Kinder?",
		"Mir tut beim Atmen die Brust weh.", "Rufen Sie mich an, falls sich etwas ändert.",
	},
	"en": {
		"What time does the pharmacy open?", "My son has had a fever since last night.", "Please sign here and write the date.",
		"Is there a toilet near here?", "The water isn't hot.", "I'd like a coffee without sugar.",
		"Don't worry, everything will be fine.", "She works in a hospital and her husband is a driver.",
		"Can I pay by card?", "The key does not fit this door.",
		"We're going to visit my parents next week.", "How old are your children?",
		"My chest hurts when I breathe.", "Call me if anything changes.",
	},
	"es": {
		"¿A qué hora abre la farmacia?", "Mi hijo tiene fiebre desde anoche.", "Firme aquí y escriba la fecha, por favor.",
		"¿Hay un baño cerca de aquí?", "El agua no está caliente.", "Quisiera un café sin azúcar.",
		"No se preocupe, todo saldrá bien.", "Ella trabaja en un hospital y su marido es conductor.",
		"¿Puedo pagar con tarjeta?", "La llave no entra en esta puerta.",
		"La semana que viene vamos a visitar a mis padres.", "¿Cuántos años tienen sus hijos?",
		"Me duele el pecho cuando respiro.", "Llámeme si cambia algo.",
	},
	"fa": {
		"داروخانه چه ساعتی باز می‌شود؟", "پسرم از دیشب تب دارد.", "لطفاً اینجا را امضا کنید و تاریخ بزنید.",
		"این نزدیکی‌ها دستشویی هست؟", "آب گرم نیست.", "یک قهوه بدون شکر می‌خواهم.",
		"نگران نباشید، همه چیز درست می‌شود.", "او در بیمارستان کار می‌کند و شوهرش راننده است.",
		"می‌توانم با کارت پرداخت کنم؟", "کلید به این در نمی‌خورد.",
		"هفته آینده به دیدن پدر و مادرم می‌رویم.", "بچه‌هایتان چند ساله هستند؟",
		"وقتی نفس می‌کشم سینه‌ام درد می‌گیرد.", "اگر چیزی عوض شد به من زنگ بزنید.",
	},
	"fr": {
		"À quelle heure ouvre la pharmacie ?", "Mon fils a de la fièvre depuis hier soir.", "Signez ici et écrivez la date, s'il vous plaît.",
		"Y a-t-il des toilettes près d'ici ?", "L'eau n'est pas chaude.", "Je voudrais un café sans sucre.",
		"Ne vous inquiétez pas, tout ira bien.", "Elle travaille dans un hôpital et son mari est chauffeur.",
		"Puis-je payer par carte ?", "La clé n'entre pas dans cette porte.",
		"La semaine prochaine, nous allons voir mes parents.", "Quel âge ont vos enfants ?",
		"J'ai mal à la poitrine quand je respire.", "Appelez-moi si quelque chose change.",
	},
	"hi": {
		"दवा की दुकान कितने बजे खुलती है?", "मेरे बेटे को कल रात से बुखार है।", "पानी गर्म नहीं है।",
		"क्या मैं कार्ड से भुगतान कर सकता हूँ?", "आपके बच्चे कितने साल के हैं?", "कुछ बदले तो मुझे फ़ोन कीजिए।",
	},
	"it": {
		"A che ora apre la farmacia?", "Mio figlio ha la febbre da ieri sera.", "Firmi qui e scriva la data, per favore.",
		"C'è un bagno qui vicino?", "L'acqua non è calda.", "Vorrei un caffè senza zucchero.",
		"Non si preoccupi, andrà tutto bene.", "Lei lavora in un ospedale e suo marito fa l'autista.",
		"Posso pagare con la carta?", "La chiave non entra in questa porta.",
		"La settimana prossima andiamo a trovare i miei genitori.", "Quanti anni hanno i suoi figli?",
		"Mi fa male il petto quando respiro.", "Mi chiami se cambia qualcosa.",
	},
	"ko": {
		"약국은 몇 시에 열어요?", "아들이 어젯밤부터 열이 나요.", "물이 뜨겁지 않아요.",
		"카드로 계산할 수 있어요?", "아이들이 몇 살이에요?", "무슨 일이 있으면 전화 주세요.",
	},
	"pt": {
		"A que horas abre a farmácia?", "Meu filho está com febre desde ontem à noite.", "Assine aqui e escreva a data, por favor.",
		"Tem um banheiro aqui perto?", "A água não está quente.", "Eu queria um café sem açúcar.",
		"Não se preocupe, vai dar tudo certo.", "Ela trabalha num hospital e o marido dela é motorista.",
		"Posso pagar com cartão?", "A chave não entra nesta porta.",
		"Na semana que vem vamos visitar os meus pais.", "Quantos anos têm os seus filhos?",
		"Sinto dor no peito quando respiro.", "Me ligue se alguma coisa mudar.",
	},
	"ru": {
		"Во сколько открывается аптека?", "У моего сына температура со вчерашней ночи.", "Распишитесь здесь и поставьте дату.",
		"Здесь рядом есть туалет?", "Вода не горячая.", "Я бы хотел кофе без сахара.",
		"Не волнуйтесь, всё будет хорошо.", "Она работает в больнице, а её муж водитель.",
		"Можно заплатить картой?", "Ключ не подходит к этой двери.",
		"На следующей неделе мы едем к моим родителям.", "Сколько лет вашим детям?",
		"У меня болит грудь, когда я дышу.", "Позвоните мне, если что-то изменится.",
	},
	"uk": {
		"О котрій відчиняється аптека?", "У мого сина гарячка з учорашньої ночі.", "Розпишіться тут і поставте дату.",
		"Тут поруч є туалет?", "Вода не гаряча.", "Я б хотів каву без цукру.",
		"Не хвилюйтеся, усе буде добре.", "Вона працює в лікарні, а її чоловік водій.",
		"Можна заплатити карткою?", "Ключ не підходить до цих дверей.",
		"Наступного тижня ми їдемо до моїх батьків.", "Скільки років вашим дітям?",
		"У мене болить у грудях, коли я дихаю.", "Зателефонуйте мені, якщо щось зміниться.",
	},
	"zh": {
		"药店几点开门？", "我儿子从昨晚开始发烧。", "水不热。",
		"可以刷卡吗？", "您的孩子多大了？", "如果有什么变化，请给我打电话。",
	},
}

// answer is a translation. Said is empty when it doesn't matter.
type answer struct{ to, text, from, said string }

// Right translations that must pass.
var tunedRight = []answer{
	{"en", "No.", "es", "No."}, {"en", "OK.", "ko", "네."}, {"ko", "OK", "en", "OK"}, {"es", "OK.", "en", "OK."},
	{"it", "No.", "en", "No."}, {"en", "Maria", "es", "María"}, {"es", "Will Smith", "en", "Will Smith"},
	{"en", "El Paso", "es", "El Paso"}, {"en", "Los Angeles", "es", "Los Ángeles"}, {"de", "Los Angeles", "en", "Los Angeles"},
	{"en", "Buenos Aires", "es", "Buenos Aires"}, {"fr", "Rio de Janeiro", "pt", "Rio de Janeiro"},
	{"en", "12 Rue de la Paix, Paris", "fr", "12 rue de la Paix, Paris"}, {"en", "415-555-0137", "es", "415-555-0137"},
	{"ko", "iPhone 15 Pro Max", "en", "iPhone 15 Pro Max"}, {"zh", "Dr. Nguyen", "en", "Dr. Nguyen"},
	{"ar", "15", "en", "15"}, {"fa", "8:45", "en", "8:45"}, {"en", "Crème brûlée.", "fr", "Crème brûlée."},
	{"de", "Pizza und Cola.", "en", "Pizza and cola."}, {"en", "A croissant and a café au lait, please.", "fr", ""},
	{"en", "My name is François Müller and I'm from São Paulo.", "fr", ""}, {"en", "We're staying at the Hotel de la Paix.", "fr", ""},
	{"es", "Me gusta la canción The Sound of Silence.", "en", ""}, {"de", "Ciao!", "it", "Ciao!"},
	{"fr", "Taxi !", "en", "Taxi!"}, {"cs", "Taxi", "en", "Taxi"}, {"en", "info@casa-verde.example.com", "es", ""},
	{"ko", "와이파이 비밀번호는 welcome1234예요.", "en", ""}, {"ru", "Москва", "uk", "Москва"},
	{"uk", "Добре.", "ru", "Хорошо."}, {"ru", "Да.", "uk", "Так."}, {"uk", "Так.", "ru", "Да."}, {"ru", "Два.", "uk", "Два."},
	{"fa", "سلام", "ar", "سلام"}, {"ar", "محمد علي", "fa", "محمد علی"}, {"fa", "محمد علی", "ar", "محمد علي"},
	{"fa", "الان نه.", "en", "Not now."}, {"ar", "لا.", "en", "No."}, {"es", "Sí.", "en", "Yes."}, {"it", "Sì.", "en", "Yes."},
	{"pt", "Sim.", "en", "Yes."}, {"cs", "Ano.", "en", "Yes."}, {"cs", "Ne.", "en", "No."}, {"fr", "Oui.", "en", "Yes."},
	{"de", "Ja.", "en", "Yes."}, {"zh", "好。", "en", "OK."}, {"hi", "नहीं।", "en", "No."}, {"ko", "네.", "en", "Yes."},
	{"en", "The word gracias means thank you.", "es", ""}, {"en", "The SIM card doesn't work.", "pt", ""},
}

var heldBackRight = []answer{
	{"en", "Yes.", "pt", "Sim."}, {"pt", "Não.", "en", "No."}, {"es", "No.", "en", "No."}, {"uk", "Ні.", "en", "No."},
	{"fr", "Non.", "it", "No."}, {"it", "Bene.", "en", "Fine."}, {"de", "Okay.", "en", "Okay."}, {"cs", "Dobře.", "en", "OK."},
	{"en", "San José", "es", "San José"}, {"en", "La Paz", "es", "La Paz"}, {"fr", "Las Vegas", "en", "Las Vegas"},
	{"de", "Le Havre", "fr", "Le Havre"}, {"en", "Ana Sofía de la Cruz", "es", "Ana Sofía de la Cruz"},
	{"it", "Ludwig van Beethoven", "de", "Ludwig van Beethoven"}, {"en", "Grace May", "en", ""}, {"es", "Mark", "en", "Mark"},
	{"en", "Calle Mayor 14", "es", "Calle Mayor 14"}, {"ru", "ул. Франка, 12", "uk", "вул. Франка, 12"},
	{"en", "Piazza San Marco 3", "it", "Piazza San Marco 3"}, {"de", "Avenue des Champs-Élysées 25", "fr", "25 avenue des Champs-Élysées"},
	{"ko", "Coca-Cola", "en", "Coca-Cola"}, {"zh", "WhatsApp", "en", "WhatsApp"}, {"ar", "Wi-Fi", "en", "Wi-Fi"},
	{"hi", "John Miller", "en", "John Miller"}, {"uk", "Google Maps", "en", "Google Maps"}, {"ru", "USB-C", "en", "USB-C"},
	{"en", "Two jalapeño burritos and a piña colada.", "es", ""}, {"en", "Déjà vu!", "fr", "Déjà vu !"},
	{"fr", "Un hamburger et un cappuccino.", "en", ""}, {"it", "Un hot dog e una birra.", "en", ""},
	{"de", "Das Meeting ist im Hotel Le Meridien.", "en", ""}, {"es", "Trabajo en The New York Times.", "en", ""},
	{"cs", "Bydlím v ulici Via Roma v Miláně.", "it", ""}, {"pt", "O Hotel Las Palmas fica ali.", "es", ""},
	{"fa", "محمد حسینی", "ar", "محمد حسيني"}, {"ar", "كريم", "fa", "کریم"}, {"ar", "جوجل", "en", "Google"}, {"fa", "بله.", "ar", "نعم."},
	{"uk", "Київ", "ru", "Киев"}, {"ru", "Іван Франко", "uk", "Іван Франко"}, {"ru", "Нет.", "en", "No."}, {"uk", "Три.", "ru", "Три."},
	{"es", "3,5 kg", "en", "3.5 kg"}, {"en", "10:30", "ar", "١٠:٣٠"}, {"hi", "₹500", "en", "₹500"}, {"en", "Ibuprofen, 200 mg.", "de", "Ibuprofen, 200 mg."},
	{"de", "Paracetamol, 500 mg.", "en", "Paracetamol, 500 mg."}, {"fr", "Restaurant.", "en", "Restaurant."},
	{"en", "Say buenos días when you come in.", "es", ""}, {"en", "The restaurant is called La Casa de las Flores.", "es", ""},
	{"pt", "Ela mora em San Diego com o Will.", "en", ""}, {"it", "Il film si chiama Die Hard.", "en", ""},
}

// Short answers left in the wrong language.
var wrongShort = []answer{
	{"en", "Gracias.", "es", "Gracias."}, {"es", "Thank you.", "en", "Thank you."}, {"en", "Guten Morgen.", "de", "Guten Morgen."},
	{"fr", "Hello.", "en", "Hello."}, {"uk", "Спасибо.", "ru", "Спасибо."}, {"ru", "Дякую.", "uk", "Дякую."},
	{"fa", "شكرا", "ar", "شكرا"}, {"ar", "متشکرم", "fa", "متشکرم"}, {"en", "Merci beaucoup.", "fr", "Merci beaucoup."},
	{"ko", "Thank you.", "en", "Thank you."}, {"zh", "Hello", "en", "Hello"}, {"en", "你好", "zh", "你好"},
	{"it", "Obrigado.", "pt", "Obrigado."}, {"en", "Děkuji.", "cs", "Děkuji."}, {"es", "Grazie.", "it", "Grazie."},
	{"en", "Hola.", "es", "Hola."}, {"de", "Bonjour.", "fr", "Bonjour."},
}
