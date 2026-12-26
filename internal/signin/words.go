package signin

import (
	"slices"
	"strconv"
	"strings"
)

// words is all that the sign-in pages say in one language. They are here and
// not in web/strings.js because these pages work without a script. Three texts are
// a title, a sentence and the button, unless it says otherwise. Nobody who speaks the languages has read
// the Spanish and the Arabic yet.
type words struct {
	language, direction string
	welcome             [3]string
	notAllowed          [3]string
	account             string
	failed              [3]string
	unavailable         [3]string
	signedIn            [3]string
	signOut             [3]string

	// Each of these links has a title, a sentence for somebody who isn't signed
	// in, and one for somebody who is.
	setUp, recover, invited        [3]string
	create, another                string // the other choice on those pages
	beOwner, beMember              string // the button to agree
	getsAccess                     string // above the account
	hasAccess, badLink, tooMany    [3]string
	ownersOnly                     [3]string
	list                           listWords
	badLabel, tooManyOpen, lastOne string
}

// listWords are for the page where an owner invites and removes people.
type listWords struct {
	Title, You, Owner               string
	Invite, InviteFor, InviteHint   string
	MakeInvite, SendInvite, HowSend string
	Open, Until, Cancel             string
	Remove, RemoveNow, Back         string
}

// written has the language for everybody else first.
var written = []words{
	{
		language: "en", direction: "ltr",
		welcome:     [3]string{"Sign in to use Hearsay", "Only the owner of this phone needs to sign in.", "Sign in"},
		notAllowed:  [3]string{"This account can’t use Hearsay", "Ask the person who runs Hearsay for an invite link, or use another account.", "Use another account"},
		account:     "You are signed in as",
		failed:      [3]string{"Sign-in failed", "Nothing was changed. Please try again.", "Try again"},
		unavailable: [3]string{"Sign-in isn’t working right now", "Please try again in a minute.", "Try again"},
		signedIn:    [3]string{"You are signed in", "If you had a conversation open, close this page to go back to it.", "Open Hearsay"},
		signOut:     [3]string{"Sign out?", "You will need to sign in again to use Hearsay on this phone.", "Sign out"},

		setUp:      [3]string{"Set up Hearsay", "Sign in, or create an account. It becomes the owner, who can invite other people.", "This account becomes the owner, and can invite other people."},
		recover:    [3]string{"Get back into Hearsay", "Sign in, or create an account. It becomes an owner, who can invite and remove people.", "This account becomes an owner, and can invite and remove people."},
		invited:    [3]string{"You are invited to use Hearsay", "Sign in, or create an account.", "Do you want to use Hearsay with this account?"},
		create:     "Create an account",
		another:    "Use another account",
		beOwner:    "Become the owner",
		beMember:   "Yes, use this account",
		getsAccess: "This account gets access",
		hasAccess:  [3]string{"You can already use Hearsay", "This link was not used up. Somebody else can still use it.", "Open Hearsay"},
		badLink:    [3]string{"This link doesn’t work", "It may be too old, or somebody has used it. Open the link again, or ask for a new one.", "Open Hearsay"},
		tooMany:    [3]string{"Please wait a minute", "Too many wrong links were opened. Then try again.", "Try again"},
		ownersOnly: [3]string{"Only an owner can open this page", "You can use Hearsay, but not invite or remove people.", "Open Hearsay"},
		list: listWords{
			Title:      "Who can use Hearsay",
			You:        "You",
			Owner:      "Owner",
			Invite:     "Invite somebody",
			InviteFor:  "Who is it for?",
			InviteHint: "Such as “Mum’s phone”. Only owners see this.",
			MakeInvite: "Make a link",
			SendInvite: "Send this link to",
			HowSend:    "Press and hold the link to copy or share it. It works once, for 7 days. It is shown only now.",
			Open:       "Invited",
			Until:      "Until",
			Cancel:     "Cancel the invite",
			Remove:     "Remove",
			RemoveNow:  "Yes, remove now",
			Back:       "Open Hearsay",
		},
		badLabel:    "Write who it is for, in at most 40 characters.",
		tooManyOpen: "There are too many open invites. Cancel one first.",
		lastOne:     "The last owner can’t be removed.",
	},
	{
		language: "es", direction: "ltr",
		welcome:     [3]string{"Inicie sesión para usar Hearsay", "Solo la persona dueña de este teléfono tiene que iniciar sesión.", "Iniciar sesión"},
		notAllowed:  [3]string{"Esta cuenta no puede usar Hearsay", "Pida un enlace de invitación a la persona encargada de Hearsay, o use otra cuenta.", "Usar otra cuenta"},
		account:     "Ha iniciado sesión como",
		failed:      [3]string{"No se pudo iniciar sesión", "No se ha cambiado nada. Inténtelo de nuevo.", "Intentar de nuevo"},
		unavailable: [3]string{"Ahora no se puede iniciar sesión", "Inténtelo de nuevo en un minuto.", "Intentar de nuevo"},
		signedIn:    [3]string{"Ha iniciado sesión", "Si tenía una conversación abierta, cierre esta página para volver a ella.", "Abrir Hearsay"},
		signOut:     [3]string{"¿Cerrar sesión?", "Tendrá que iniciar sesión otra vez para usar Hearsay en este teléfono.", "Cerrar sesión"},

		setUp:      [3]string{"Configurar Hearsay", "Inicie sesión o cree una cuenta. Será la cuenta propietaria, que puede invitar a otras personas.", "Esta cuenta será la propietaria y podrá invitar a otras personas."},
		recover:    [3]string{"Volver a entrar en Hearsay", "Inicie sesión o cree una cuenta. Será una cuenta propietaria, que puede invitar y quitar a personas.", "Esta cuenta será propietaria y podrá invitar y quitar a personas."},
		invited:    [3]string{"Le han invitado a usar Hearsay", "Inicie sesión o cree una cuenta.", "¿Quiere usar Hearsay con esta cuenta?"},
		create:     "Crear una cuenta",
		another:    "Usar otra cuenta",
		beOwner:    "Ser propietario",
		beMember:   "Sí, usar esta cuenta",
		getsAccess: "Esta cuenta tendrá acceso",
		hasAccess:  [3]string{"Ya puede usar Hearsay", "Este enlace no se ha gastado. Otra persona todavía puede usarlo.", "Abrir Hearsay"},
		badLink:    [3]string{"Este enlace no funciona", "Puede ser demasiado antiguo, o alguien ya lo ha usado. Abra el enlace otra vez o pida uno nuevo.", "Abrir Hearsay"},
		tooMany:    [3]string{"Espere un minuto", "Se han abierto demasiados enlaces incorrectos. Después, inténtelo de nuevo.", "Intentar de nuevo"},
		ownersOnly: [3]string{"Solo un propietario puede abrir esta página", "Usted puede usar Hearsay, pero no invitar ni quitar a personas.", "Abrir Hearsay"},
		list: listWords{
			Title:      "Quién puede usar Hearsay",
			You:        "Usted",
			Owner:      "Propietario",
			Invite:     "Invitar a alguien",
			InviteFor:  "¿Para quién es?",
			InviteHint: "Por ejemplo, «Teléfono de mamá». Solo lo ven los propietarios.",
			MakeInvite: "Crear un enlace",
			SendInvite: "Envíe este enlace a",
			HowSend:    "Mantenga pulsado el enlace para copiarlo o compartirlo. Funciona una vez, durante 7 días. Solo se muestra ahora.",
			Open:       "Invitaciones",
			Until:      "Hasta",
			Cancel:     "Cancelar la invitación",
			Remove:     "Quitar",
			RemoveNow:  "Sí, quitar ahora",
			Back:       "Abrir Hearsay",
		},
		badLabel:    "Escriba para quién es, con 40 caracteres como máximo.",
		tooManyOpen: "Hay demasiadas invitaciones abiertas. Cancele una primero.",
		lastOne:     "No se puede quitar al último propietario.",
	},
	{
		language: "ar", direction: "rtl",
		welcome:     [3]string{"سجّل الدخول لاستخدام Hearsay", "صاحب هذا الهاتف فقط يحتاج إلى تسجيل الدخول.", "تسجيل الدخول"},
		notAllowed:  [3]string{"لا يمكن لهذا الحساب استخدام Hearsay", "اطلب رابط دعوة من المسؤول عن Hearsay، أو استخدم حسابًا آخر.", "استخدام حساب آخر"},
		account:     "سجّلت الدخول باسم",
		failed:      [3]string{"تعذّر تسجيل الدخول", "لم يتغيّر شيء. حاول مرة أخرى.", "حاول مرة أخرى"},
		unavailable: [3]string{"تسجيل الدخول لا يعمل الآن", "حاول مرة أخرى بعد دقيقة.", "حاول مرة أخرى"},
		signedIn:    [3]string{"تم تسجيل الدخول", "إذا كانت لديك محادثة مفتوحة، فأغلق هذه الصفحة للعودة إليها.", "فتح Hearsay"},
		signOut:     [3]string{"هل تريد تسجيل الخروج؟", "ستحتاج إلى تسجيل الدخول مرة أخرى لاستخدام Hearsay على هذا الهاتف.", "تسجيل الخروج"},

		setUp:      [3]string{"إعداد Hearsay", "سجّل الدخول أو أنشئ حسابًا. سيصبح حساب المالك الذي يمكنه دعوة الآخرين.", "سيصبح هذا الحساب حساب المالك، ويمكنه دعوة الآخرين."},
		recover:    [3]string{"العودة إلى Hearsay", "سجّل الدخول أو أنشئ حسابًا. سيصبح حساب مالك يمكنه دعوة الأشخاص وإزالتهم.", "سيصبح هذا الحساب حساب مالك، ويمكنه دعوة الأشخاص وإزالتهم."},
		invited:    [3]string{"أنت مدعو لاستخدام Hearsay", "سجّل الدخول أو أنشئ حسابًا.", "هل تريد استخدام Hearsay بهذا الحساب؟"},
		create:     "إنشاء حساب",
		another:    "استخدام حساب آخر",
		beOwner:    "أن أصبح المالك",
		beMember:   "نعم، استخدم هذا الحساب",
		getsAccess: "سيحصل هذا الحساب على الإذن",
		hasAccess:  [3]string{"يمكنك استخدام Hearsay بالفعل", "لم يُستهلك هذا الرابط. لا يزال بإمكان شخص آخر استخدامه.", "فتح Hearsay"},
		badLink:    [3]string{"هذا الرابط لا يعمل", "ربما أصبح قديمًا أو استخدمه شخص ما. افتح الرابط مرة أخرى أو اطلب رابطًا جديدًا.", "فتح Hearsay"},
		tooMany:    [3]string{"انتظر دقيقة من فضلك", "فُتحت روابط خاطئة كثيرة. حاول مرة أخرى بعد ذلك.", "حاول مرة أخرى"},
		ownersOnly: [3]string{"يمكن للمالك فقط فتح هذه الصفحة", "يمكنك استخدام Hearsay، لكن لا يمكنك دعوة الأشخاص أو إزالتهم.", "فتح Hearsay"},
		list: listWords{
			Title:      "من يمكنه استخدام Hearsay",
			You:        "أنت",
			Owner:      "المالك",
			Invite:     "دعوة شخص",
			InviteFor:  "لمن الدعوة؟",
			InviteHint: "مثل «هاتف أمي». يراه المالكون فقط.",
			MakeInvite: "إنشاء رابط",
			SendInvite: "أرسل هذا الرابط إلى",
			HowSend:    "اضغط مطولًا على الرابط لنسخه أو مشاركته. يعمل مرة واحدة خلال 7 أيام. لن يظهر مرة أخرى.",
			Open:       "الدعوات",
			Until:      "حتى",
			Cancel:     "إلغاء الدعوة",
			Remove:     "إزالة",
			RemoveNow:  "نعم، أزِل الآن",
			Back:       "فتح Hearsay",
		},
		badLabel:    "اكتب لمن الدعوة، بما لا يزيد عن 40 حرفًا.",
		tooManyOpen: "توجد دعوات مفتوحة كثيرة. ألغِ واحدة أولًا.",
		lastOne:     "لا يمكن إزالة آخر مالك.",
	},
}

// wordsFor picks the language that the browser likes best, from its
// Accept-Language header.
func wordsFor(header string) words {
	best, liked := written[0], 0.0
	for part := range strings.SplitSeq(header, ",") {
		tag, rest, _ := strings.Cut(part, ";")
		primary, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
		quality := 1.0
		if q, ok := strings.CutPrefix(strings.TrimSpace(rest), "q="); ok {
			quality, _ = strconv.ParseFloat(q, 64)
		}
		i := slices.IndexFunc(written, func(w words) bool { return w.language == primary })
		if i >= 0 && quality > liked {
			best, liked = written[i], quality
		}
	}
	return best
}
