package i18n

import (
	"Billy/agent/internal/logger"
	"embed"
	"fmt"
	"sync"

	"github.com/BurntSushi/toml"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed locales/*.toml
var localeFS embed.FS

var (
	bundle      *i18n.Bundle
	localizers  map[string]*i18n.Localizer
	currentLang string = LangEN
	mu          sync.RWMutex
)

const (
	LangEN = "en"
	LangRU = "ru"
)

var Available = []string{LangEN, LangRU}

func Init(defaultLang string) error {
	bundle = i18n.NewBundle(language.English)

	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)

	localizers = make(map[string]*i18n.Localizer)

	for _, lang := range Available {
		path := fmt.Sprintf("locales/active.%s.toml", lang)
		logger.Info(path)
		if _, err := bundle.LoadMessageFileFS(localeFS, path); err != nil {
			return fmt.Errorf("failed to load %s locale: %w", lang, err)
		}
		localizers[lang] = i18n.NewLocalizer(bundle, lang)
	}

	currentLang = defaultLang
	return nil
}

func T(key string) string {
	return Tf(key, nil)
}

func Tf(key string, data interface{}) string {
	mu.RLock()
	lang := currentLang
	mu.RUnlock()

	return TForLang(lang, key, data)
}

func TForLang(lang string, key string, data interface{}) string {
	mu.RLock()
	localizer, exists := localizers[lang]
	mu.RUnlock()

	if !exists {
		mu.RLock()
		localizer = localizers[currentLang]
		mu.RUnlock()
	}

	if localizer == nil {
		return key
	}

	msg, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    key,
		TemplateData: data,
	})
	if err != nil {
		return key
	}

	return msg
}

func SetLanguage(lang string) {
	mu.Lock()
	defer mu.Unlock()
	currentLang = lang
}

func GetCurrent() string {
	return currentLang
}
