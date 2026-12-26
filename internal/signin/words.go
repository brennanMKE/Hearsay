package signin

import (
	"slices"
	"strconv"
	"strings"
)

// words is all that the sign-in pages say in one language. They are here and
// not in web/strings.js because these pages work without a script. Each has a
// title, a sentence and the button. Nobody who speaks the languages has read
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
}

// written has the language for everybody else first.
var written = []words{
	{
		language: "en", direction: "ltr",
		welcome:     [3]string{"Sign in to use Hearsay", "Only the owner of this phone needs to sign in.", "Sign in"},
		notAllowed:  [3]string{"This account can’t use Hearsay", "Ask the person who runs Hearsay to add your account, or use another one.", "Use another account"},
		account:     "Your account ID",
		failed:      [3]string{"Sign-in failed", "Nothing was changed. Please try again.", "Try again"},
		unavailable: [3]string{"Sign-in isn’t working right now", "Please try again in a minute.", "Try again"},
		signedIn:    [3]string{"You are signed in", "If you had a conversation open, close this page to go back to it.", "Open Hearsay"},
		signOut:     [3]string{"Sign out?", "You will need to sign in again to use Hearsay on this phone.", "Sign out"},
	},
	{
		language: "es", direction: "ltr",
		welcome:     [3]string{"Inicie sesión para usar Hearsay", "Solo la persona dueña de este teléfono tiene que iniciar sesión.", "Iniciar sesión"},
		notAllowed:  [3]string{"Esta cuenta no puede usar Hearsay", "Pida a la persona encargada de Hearsay que añada su cuenta, o use otra.", "Usar otra cuenta"},
		account:     "El identificador de su cuenta",
		failed:      [3]string{"No se pudo iniciar sesión", "No se ha cambiado nada. Inténtelo de nuevo.", "Intentar de nuevo"},
		unavailable: [3]string{"Ahora no se puede iniciar sesión", "Inténtelo de nuevo en un minuto.", "Intentar de nuevo"},
		signedIn:    [3]string{"Ha iniciado sesión", "Si tenía una conversación abierta, cierre esta página para volver a ella.", "Abrir Hearsay"},
		signOut:     [3]string{"¿Cerrar sesión?", "Tendrá que iniciar sesión otra vez para usar Hearsay en este teléfono.", "Cerrar sesión"},
	},
	{
		language: "ar", direction: "rtl",
		welcome:     [3]string{"سجّل الدخول لاستخدام Hearsay", "صاحب هذا الهاتف فقط يحتاج إلى تسجيل الدخول.", "تسجيل الدخول"},
		notAllowed:  [3]string{"لا يمكن لهذا الحساب استخدام Hearsay", "اطلب من المسؤول عن Hearsay إضافة حسابك، أو استخدم حسابًا آخر.", "استخدام حساب آخر"},
		account:     "معرّف حسابك",
		failed:      [3]string{"تعذّر تسجيل الدخول", "لم يتغيّر شيء. حاول مرة أخرى.", "حاول مرة أخرى"},
		unavailable: [3]string{"تسجيل الدخول لا يعمل الآن", "حاول مرة أخرى بعد دقيقة.", "حاول مرة أخرى"},
		signedIn:    [3]string{"تم تسجيل الدخول", "إذا كانت لديك محادثة مفتوحة، فأغلق هذه الصفحة للعودة إليها.", "فتح Hearsay"},
		signOut:     [3]string{"هل تريد تسجيل الخروج؟", "ستحتاج إلى تسجيل الدخول مرة أخرى لاستخدام Hearsay على هذا الهاتف.", "تسجيل الخروج"},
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
