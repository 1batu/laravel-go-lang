package lang

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/console"
)

func (l *Lang) registerCommands(app *laravel.Registrar) {
	app.Commands(&publishCommand{basePath: app.Config().App.BasePath})
}

type publishCommand struct {
	basePath string
}

func (*publishCommand) Name() string { return "lang:publish" }
func (*publishCommand) Description() string {
	return "Publish embedded translation files to the application's lang directory"
}

func (*publishCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "LOCALE", Description: "The locales to publish, such as tr or en", Required: true, Many: true},
	}
}

func (cmd *publishCommand) Run(_ context.Context, c *console.Console) error {
	if len(c.Args) == 0 {
		return console.Usagef("at least one locale is required")
	}

	embedded, err := embeddedTranslations()
	if err != nil {
		return err
	}

	available, err := embeddedLocales(embedded)
	if err != nil {
		return err
	}

	for _, locale := range c.Args {
		if !slices.Contains(available, locale) {
			return fmt.Errorf("lang: unknown locale %q", locale)
		}
	}

	for _, locale := range c.Args {
		if err := publishLocale(c, embedded, cmd.basePath, locale); err != nil {
			return err
		}
	}

	return nil
}

func embeddedLocales(fsys fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}

	var locales []string
	for _, entry := range entries {
		if entry.IsDir() {
			locales = append(locales, entry.Name())
		}
	}

	return locales, nil
}

func publishLocale(c *console.Console, fsys fs.FS, basePath, locale string) error {
	return fs.WalkDir(fsys, locale, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}

		target := filepath.Join("lang", filepath.FromSlash(name))
		display := filepath.ToSlash(target)
		full := filepath.Join(basePath, target)

		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}

		err = createFileExclusive(full, data)
		if errors.Is(err, fs.ErrExist) {
			c.Warn("Translation `" + display + "` already exists, so it was left as it is.")
			return nil
		}
		if err != nil {
			return err
		}

		c.Success("Translation copied to `" + display + "`.")
		return nil
	})
}

func createFileExclusive(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}

	return f.Close()
}
