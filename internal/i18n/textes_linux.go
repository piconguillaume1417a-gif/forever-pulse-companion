package i18n

// textesHorsWindows : les seuls textes qui nomment Windows (Gestionnaire
// d'identifiants, démarrage de Windows, horloge de la barre des tâches), dans
// les neuf langues, tels que les montre le Compagnon Linux. Ils remplacent les
// textes Windows au démarrage hors Windows (i18n_other.go). La table est
// compilée partout pour que i18n_test.go la vérifie aussi sous Windows.
var textesHorsWindows = map[Lang]map[string]string{
	EN: {
		"connect.vault":       "Unable to save the credential in the system keyring%s",
		"win.autostart":       "Start at login",
		"tip.autostart":       "At login, the companion starts quietly in the background.",
		"tip.minimize":        "Minimizes the window (Esc); the companion keeps running in the background.",
		"uninstall.confirm":   "Uninstall Forever Pulse Companion?\n\nThis removes the start-at-login entry, the token stored in the system keyring, all local data (%s) and the program itself.\n\nBatches not sent yet will be lost. Remember to revoke the token on the website's token page too.",
		"uninstall.autostart": "start at login: %s",
		"uninstall.cred":      "token in the system keyring: %s",
	},
	FR: {
		"connect.vault":       "Impossible d’enregistrer l’autorisation dans le trousseau du système%s",
		"win.autostart":       "Lancer à la connexion",
		"tip.autostart":       "À l’ouverture de session, le compagnon se lance discrètement en arrière-plan.",
		"tip.minimize":        "Réduit la fenêtre (Échap) ; le compagnon continue en arrière-plan.",
		"uninstall.confirm":   "Désinstaller Forever Pulse Companion ?\n\nCela retire le lancement à la connexion, le jeton rangé dans le trousseau du système, toutes les données locales (%s) et le programme lui-même.\n\nLes lots pas encore envoyés seront perdus. Pensez aussi à révoquer le jeton sur la page des jetons du site.",
		"uninstall.autostart": "lancement à la connexion : %s",
		"uninstall.cred":      "jeton du trousseau du système : %s",
	},
	ES: {
		"connect.vault":       "No se pudo guardar la credencial en el llavero del sistema%s",
		"win.autostart":       "Abrir al iniciar sesión",
		"tip.autostart":       "Al iniciar sesión, Companion se abre discretamente en segundo plano.",
		"tip.minimize":        "Minimiza la ventana (Esc); Companion sigue funcionando en segundo plano.",
		"uninstall.confirm":   "¿Desinstalar Forever Pulse Companion?\n\nSe eliminarán el inicio al abrir sesión, el token guardado en el llavero del sistema, todos los datos locales (%s) y el propio programa.\n\nLos lotes aún no enviados se perderán. Recuerda revocar también el token en la página de tokens del sitio.",
		"uninstall.autostart": "inicio al abrir sesión: %s",
		"uninstall.cred":      "token del llavero del sistema: %s",
	},
	PT: {
		"connect.vault":       "Não foi possível salvar a credencial no chaveiro do sistema%s",
		"win.autostart":       "Iniciar ao entrar na sessão",
		"tip.autostart":       "Ao entrar na sessão, o Companion abre discretamente em segundo plano.",
		"tip.minimize":        "Minimiza a janela (Esc); o Companion continua rodando em segundo plano.",
		"uninstall.confirm":   "Desinstalar o Forever Pulse Companion?\n\nIsso remove a inicialização ao entrar na sessão, o token guardado no chaveiro do sistema, todos os dados locais (%s) e o próprio programa.\n\nOs lotes ainda não enviados serão perdidos. Lembre-se também de revogar o token na página de tokens do site.",
		"uninstall.autostart": "início ao entrar na sessão: %s",
		"uninstall.cred":      "token no chaveiro do sistema: %s",
	},
	IT: {
		"connect.vault":       "Impossibile salvare la credenziale nel portachiavi di sistema%s",
		"win.autostart":       "Avvia all’accesso",
		"tip.autostart":       "All’accesso, il Companion parte in silenzio in background.",
		"tip.minimize":        "Riduce a icona la finestra (Esc); il Companion continua a funzionare in background.",
		"uninstall.confirm":   "Disinstallare Forever Pulse Companion?\n\nVerranno rimossi l’avvio all’accesso, il token salvato nel portachiavi di sistema, tutti i dati locali (%s) e il programma stesso.\n\nI lotti non ancora inviati andranno persi. Ricorda di revocare il token anche nella pagina dei token del sito.",
		"uninstall.autostart": "avvio all’accesso: %s",
		"uninstall.cred":      "token nel portachiavi di sistema: %s",
	},
	DE: {
		"connect.vault":       "Anmeldeinformationen konnten nicht im Schlüsselbund des Systems gespeichert werden%s",
		"win.autostart":       "Bei der Anmeldung starten",
		"tip.autostart":       "Bei der Anmeldung startet der Companion unauffällig im Hintergrund.",
		"tip.minimize":        "Minimiert das Fenster (Esc); der Companion läuft im Hintergrund weiter.",
		"uninstall.confirm":   "Forever Pulse Companion deinstallieren?\n\nDabei werden der Autostart bei der Anmeldung, das im Schlüsselbund des Systems gespeicherte Token, alle lokalen Daten (%s) und das Programm selbst entfernt.\n\nNoch nicht gesendete Pakete gehen verloren. Denk daran, das Token auch auf der Token-Seite der Website zu widerrufen.",
		"uninstall.autostart": "Autostart bei der Anmeldung: %s",
		"uninstall.cred":      "Token im Schlüsselbund des Systems: %s",
	},
	RU: {
		"connect.vault":       "Не удалось сохранить учетные данные в системном хранилище ключей%s",
		"win.autostart":       "Запускать при входе в систему",
		"tip.autostart":       "При входе в систему Companion тихо запускается в фоновом режиме.",
		"tip.minimize":        "Сворачивает окно (Esc); Companion продолжает работать в фоновом режиме.",
		"uninstall.confirm":   "Удалить Forever Pulse Companion?\n\nБудут удалены автозапуск при входе в систему, токен в системном хранилище ключей, все локальные данные (%s) и сама программа.\n\nНеотправленные пакеты будут потеряны. Не забудьте также отозвать токен на странице токенов сайта.",
		"uninstall.autostart": "автозапуск при входе в систему: %s",
		"uninstall.cred":      "токен в системном хранилище ключей: %s",
	},
	ZH: {
		"connect.vault":       "无法将凭据保存到系统密钥环%s",
		"win.autostart":       "登录时启动",
		"tip.autostart":       "登录后，Companion会在后台静默启动。",
		"tip.minimize":        "最小化窗口（Esc）；Companion会在后台继续运行。",
		"uninstall.confirm":   "要卸载Forever Pulse Companion吗？\n\n这将移除登录时启动项、存储在系统密钥环中的令牌、所有本地数据（%s）以及程序本身。\n\n尚未发送的批次将会丢失。别忘了也在网站的令牌页面上撤销该令牌。",
		"uninstall.autostart": "登录时启动：%s",
		"uninstall.cred":      "系统密钥环中的令牌：%s",
	},
	KO: {
		"connect.vault":       "시스템 키링에 자격 증명을 저장할 수 없습니다%s",
		"win.autostart":       "로그인 시 실행",
		"tip.autostart":       "로그인하면 Companion이 백그라운드에서 조용히 실행됩니다.",
		"tip.minimize":        "창을 최소화합니다(Esc). Companion은 백그라운드에서 계속 실행됩니다.",
		"uninstall.confirm":   "Forever Pulse Companion을 제거하시겠습니까?\n\n로그인 시 실행 항목, 시스템 키링에 저장된 토큰, 모든 로컬 데이터(%s), 프로그램 자체가 제거됩니다.\n\n아직 전송하지 않은 묶음은 사라집니다. 사이트의 토큰 페이지에서 토큰도 취소하세요.",
		"uninstall.autostart": "로그인 시 실행: %s",
		"uninstall.cred":      "시스템 키링의 토큰: %s",
	},
}

// appliquerHorsWindows remplace les textes Windows par ceux de textesHorsWindows.
func appliquerHorsWindows() {
	for _, g := range langues {
		for k, s := range textesHorsWindows[g.code] {
			g.textes[k] = s
		}
	}
}
