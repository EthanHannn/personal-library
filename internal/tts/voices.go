package tts

type Voice struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Tier               string `json:"tier"`
	Lang               string `json:"lang"`
	MicroUSDPerChar    int64  `json:"microUsdPerChar"`
	SupportsStyle      bool   `json:"supportsStyle,omitempty"`
	modelName          string
	upstreamName       string
	minReserveMicroUSD int64
}

const defaultVoice = "cmn-CN-Chirp3-HD-Aoede"

var voices = []Voice{
	legacyVoice(defaultVoice, "Aoede（女声 · Chirp 3 HD）", "chirp3-hd", 30),
	legacyVoice("cmn-CN-Chirp3-HD-Leda", "Leda（女声 · Chirp 3 HD）", "chirp3-hd", 30),
	legacyVoice("cmn-CN-Chirp3-HD-Kore", "Kore（女声 · Chirp 3 HD）", "chirp3-hd", 30),
	legacyVoice("cmn-CN-Chirp3-HD-Zephyr", "Zephyr（女声 · Chirp 3 HD）", "chirp3-hd", 30),
	legacyVoice("cmn-CN-Chirp3-HD-Charon", "Charon（男声 · Chirp 3 HD）", "chirp3-hd", 30),
	legacyVoice("cmn-CN-Chirp3-HD-Fenrir", "Fenrir（男声 · Chirp 3 HD）", "chirp3-hd", 30),
	legacyVoice("cmn-CN-Chirp3-HD-Orus", "Orus（男声 · Chirp 3 HD）", "chirp3-hd", 30),
	legacyVoice("cmn-CN-Chirp3-HD-Puck", "Puck（男声 · Chirp 3 HD）", "chirp3-hd", 30),
	legacyVoice("cmn-CN-Wavenet-A", "标准女声 A（WaveNet · 省额度）", "wavenet", 4),
	legacyVoice("cmn-CN-Wavenet-B", "标准男声 B（WaveNet · 省额度）", "wavenet", 4),
	legacyVoice("cmn-CN-Wavenet-C", "沉稳男声 C（WaveNet · 省额度）", "wavenet", 4),
	legacyVoice("cmn-CN-Wavenet-D", "温和女声 D（WaveNet · 省额度）", "wavenet", 4),
	legacyVoice("cmn-CN-Standard-A", "基础女声 A（Standard · 省额度）", "standard", 4),
	legacyVoice("cmn-CN-Standard-B", "基础男声 B（Standard · 省额度）", "standard", 4),
	legacyVoice("cmn-CN-Standard-C", "基础男声 C（Standard · 省额度）", "standard", 4),
	legacyVoice("cmn-CN-Standard-D", "基础女声 D（Standard · 省额度）", "standard", 4),
	geminiVoice("Aoede", "温婉女声", "flash", "Flash 情感", 150, 3000),
	geminiVoice("Leda", "清亮女声", "flash", "Flash 情感", 150, 3000),
	geminiVoice("Kore", "知性女声", "flash", "Flash 情感", 150, 3000),
	geminiVoice("Zephyr", "明快女声", "flash", "Flash 情感", 150, 3000),
	geminiVoice("Charon", "沉稳男声", "flash", "Flash 情感", 150, 3000),
	geminiVoice("Fenrir", "厚重男声", "flash", "Flash 情感", 150, 3000),
	geminiVoice("Orus", "低沉男声", "flash", "Flash 情感", 150, 3000),
	geminiVoice("Puck", "灵动男声", "flash", "Flash 情感", 150, 3000),
	geminiVoice("Aoede", "温婉女声", "pro", "Pro 精听", 300, 6000),
	geminiVoice("Leda", "清亮女声", "pro", "Pro 精听", 300, 6000),
	geminiVoice("Charon", "沉稳男声", "pro", "Pro 精听", 300, 6000),
	geminiVoice("Fenrir", "厚重男声", "pro", "Pro 精听", 300, 6000),
}

func findVoice(id string) (Voice, bool) {
	for _, voice := range voices {
		if voice.ID == id {
			return voice, true
		}
	}
	return Voice{}, false
}

func (v Voice) available(enableGemini bool) bool {
	return enableGemini || v.modelName == ""
}

func legacyVoice(id, name, tier string, rate int64) Voice {
	return Voice{ID: id, Name: name, Tier: tier, Lang: "cmn-CN", MicroUSDPerChar: rate, upstreamName: id}
}

func geminiVoice(name, description, variant, label string, rate, minimum int64) Voice {
	tier := "gemini-" + variant
	return Voice{
		ID: tier + ":" + name, Name: name + " · " + description + "（Gemini " + label + "）",
		Tier: tier, Lang: "cmn-CN", MicroUSDPerChar: rate, SupportsStyle: true,
		modelName: "gemini-2.5-" + variant + "-tts", upstreamName: name, minReserveMicroUSD: minimum,
	}
}

type Style struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	prompt      string
}

const defaultStyle = "story"

var styles = []Style{
	{defaultStyle, "有声书", "旁白沉稳、对话随剧情带情绪起伏", "用自然生动的中文有声书语气，只朗读正文。旁白沉稳，对话随剧情起伏并适时停顿。"},
	{"calm", "舒缓睡前", "轻柔温暖、节奏略慢", "只朗读正文。使用轻柔温暖的中文，节奏略慢，停顿舒缓。"},
	{"dramatic", "戏剧演绎", "感染力强、情绪张力更鲜明", "只朗读正文。用有感染力的中文演绎剧情，突出人物对话和情绪张力。"},
	{"plain", "自然克制", "清晰流畅、不夸张", "只朗读正文。使用清晰流畅的中文，语气自然克制，停顿适度。"},
}

func findStyle(id string) (Style, bool) {
	if id == "" {
		id = defaultStyle
	}
	for _, style := range styles {
		if style.ID == id {
			return style, true
		}
	}
	return Style{}, false
}
