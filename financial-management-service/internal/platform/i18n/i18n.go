package i18n

import (
	"context"
	"embed"
	"fmt"
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type Lang string

const (
	EN Lang = "en"
	VI Lang = "vi"
)

const Default = EN

type Params map[string]any

//go:embed locales/*.yaml
var localeFiles embed.FS

var catalogs = mustLoad()

func mustLoad() map[Lang]map[string]string {
	files, err := localeFiles.ReadDir("locales")
	if err != nil {
		panic(err)
	}
	result := make(map[Lang]map[string]string, len(files))
	for _, file := range files {
		data, err := localeFiles.ReadFile("locales/" + file.Name())
		if err != nil {
			panic(err)
		}
		var tree map[string]any
		if err := yaml.Unmarshal(data, &tree); err != nil {
			panic(fmt.Sprintf("i18n: %s: %v", file.Name(), err))
		}
		catalog := map[string]string{}
		flatten("", tree, catalog)
		result[Lang(strings.TrimSuffix(file.Name(), path.Ext(file.Name())))] = catalog
	}
	if _, ok := result[Default]; !ok {
		panic("i18n: missing locales/" + string(Default) + ".yaml")
	}
	return result
}

func flatten(prefix string, tree map[string]any, out map[string]string) {
	for key, value := range tree {
		switch v := value.(type) {
		case map[string]any:
			flatten(prefix+key+".", v, out)
		default:
			out[prefix+key] = fmt.Sprint(v)
		}
	}
}

func Languages() []Lang {
	langs := make([]Lang, 0, len(catalogs))
	for lang := range catalogs {
		langs = append(langs, lang)
	}
	sort.Slice(langs, func(i, j int) bool {
		if langs[i] == Default || langs[j] == Default {
			return langs[i] == Default
		}
		return langs[i] < langs[j]
	})
	return langs
}

func Supported(lang string) bool {
	_, ok := catalogs[Lang(lang)]
	return ok
}

func Parse(header string) Lang {
	for _, part := range strings.Split(header, ",") {
		tag := strings.TrimSpace(strings.SplitN(part, ";", 2)[0])
		primary := strings.ToLower(strings.SplitN(tag, "-", 2)[0])
		if Supported(primary) {
			return Lang(primary)
		}
	}
	return Default
}

func T(lang Lang, key string, params Params) string {
	text, ok := catalogs[lang][key]
	if !ok {
		if text, ok = catalogs[Default][key]; !ok {
			text = key
		}
	}
	for name, value := range params {
		text = strings.ReplaceAll(text, "{"+name+"}", fmt.Sprint(value))
	}
	return text
}

type contextKey struct{}

func WithLang(ctx context.Context, lang Lang) context.Context {
	return context.WithValue(ctx, contextKey{}, lang)
}

func FromContext(ctx context.Context) Lang {
	if lang, ok := ctx.Value(contextKey{}).(Lang); ok {
		return lang
	}
	return Default
}
