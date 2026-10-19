package i18n

import (
	"embed"
	"fmt"
	"sync"

	"github.com/BurntSushi/toml"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

//go:embed locales/*.toml
var localeFS embed.FS

var (
	bundle     *i18n.Bundle
	localizers map[string]*i18n.Localizer
	mu         sync.RWMutex
	currentTag string
)

var supportedTags = []language.Tag{
	language.English, // "en"
	language.Russian, // "ru"
}

var DefaultTag = language.English.String()

func Init(defaultLang string) error {
	bundle = i18n.NewBundle(language.Make(defaultLang))
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)

	localizers = make(map[string]*i18n.Localizer)

	for _, tag := range supportedTags {
		langStr := tag.String()

		path := fmt.Sprintf("locales/active.%s.toml", langStr)
		if _, err := bundle.LoadMessageFileFS(localeFS, path); err != nil {
			return fmt.Errorf("failed to load %s locale file: %w", langStr, err)
		}

		localizers[langStr] = i18n.NewLocalizer(bundle, langStr)
	}

	currentTag = defaultLang
	return nil
}

func GetAvailable() map[string]string {
	mu.RLock()
	defer mu.RUnlock()

	languages := make(map[string]string, len(supportedTags))

	for _, tag := range supportedTags {
		languages[tag.String()] = display.Self.Name(tag)
	}

	return languages
}

func T(key string) string {
	return Tf(key, nil)
}

func Tf(key string, data interface{}) string {
	mu.RLock()
	lang := currentTag
	mu.RUnlock()

	return TForLang(lang, key, data)
}

func TForLang(lang string, key string, data interface{}) string {
	mu.RLock()
	localizer, exists := localizers[lang]
	mu.RUnlock()

	if !exists {
		mu.RLock()
		localizer = localizers[currentTag]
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

func SetLanguage(tag string) {
	mu.Lock()
	defer mu.Unlock()

	for _, t := range supportedTags {
		if t.String() == tag {
			currentTag = tag
			return
		}
	}
}

func GetCurrent() (string, string) {
	mu.RLock()
	lang := currentTag
	mu.RUnlock()

	var name string
	for t, l := range GetAvailable() {
		if t == lang {
			name = l
		}
	}
	return lang, name
}
