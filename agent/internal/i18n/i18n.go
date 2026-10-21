package i18n

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"fmt"
	"io"
	"sync"

	"Billy/agent/internal/injected"

	"github.com/BurntSushi/toml"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

func decodeLocale(b64 string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, err
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return io.ReadAll(zr)
}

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

		b64 := injected.LocaleData()[langStr]
		if b64 == "" {
			continue
		}

		raw, err := decodeLocale(b64)
		if err != nil {
			return fmt.Errorf("failed to decode %s locale: %w", langStr, err)
		}
		if _, err := bundle.ParseMessageFileBytes(raw, fmt.Sprintf("active.%s.toml", langStr)); err != nil {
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
