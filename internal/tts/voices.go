package tts

type Voice struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Tier            string `json:"tier"`
	Lang            string `json:"lang"`
	MicroUSDPerChar int64  `json:"microUsdPerChar"`
}

const defaultVoice = "cmn-CN-Chirp3-HD-Aoede"

var voices = []Voice{
	{defaultVoice, "Aoede（女声 · Chirp 3 HD）", "chirp3-hd", "cmn-CN", 30},
	{"cmn-CN-Chirp3-HD-Leda", "Leda（女声 · Chirp 3 HD）", "chirp3-hd", "cmn-CN", 30},
	{"cmn-CN-Chirp3-HD-Kore", "Kore（女声 · Chirp 3 HD）", "chirp3-hd", "cmn-CN", 30},
	{"cmn-CN-Chirp3-HD-Zephyr", "Zephyr（女声 · Chirp 3 HD）", "chirp3-hd", "cmn-CN", 30},
	{"cmn-CN-Chirp3-HD-Charon", "Charon（男声 · Chirp 3 HD）", "chirp3-hd", "cmn-CN", 30},
	{"cmn-CN-Chirp3-HD-Fenrir", "Fenrir（男声 · Chirp 3 HD）", "chirp3-hd", "cmn-CN", 30},
	{"cmn-CN-Chirp3-HD-Orus", "Orus（男声 · Chirp 3 HD）", "chirp3-hd", "cmn-CN", 30},
	{"cmn-CN-Chirp3-HD-Puck", "Puck（男声 · Chirp 3 HD）", "chirp3-hd", "cmn-CN", 30},
	{"cmn-CN-Wavenet-A", "标准女声 A（WaveNet · 省额度）", "wavenet", "cmn-CN", 4},
	{"cmn-CN-Wavenet-B", "标准男声 B（WaveNet · 省额度）", "wavenet", "cmn-CN", 4},
	{"cmn-CN-Wavenet-C", "沉稳男声 C（WaveNet · 省额度）", "wavenet", "cmn-CN", 4},
	{"cmn-CN-Wavenet-D", "温和女声 D（WaveNet · 省额度）", "wavenet", "cmn-CN", 4},
	{"cmn-CN-Standard-A", "基础女声 A（Standard · 省额度）", "standard", "cmn-CN", 4},
	{"cmn-CN-Standard-B", "基础男声 B（Standard · 省额度）", "standard", "cmn-CN", 4},
	{"cmn-CN-Standard-C", "基础男声 C（Standard · 省额度）", "standard", "cmn-CN", 4},
	{"cmn-CN-Standard-D", "基础女声 D（Standard · 省额度）", "standard", "cmn-CN", 4},
}

func findVoice(id string) (Voice, bool) {
	for _, voice := range voices {
		if voice.ID == id {
			return voice, true
		}
	}
	return Voice{}, false
}
