package migrator

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	upSuffix   = ".up.sql"
	downSuffix = ".down.sql"
)

var (
	validName   = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	createTable = regexp.MustCompile(`^create_([a-z0-9_]+)_table$`)
)

type Migration struct {
	Name string
	Up   string
	Down string
}

func Load(source fs.FS) ([]Migration, error) {
	files, err := fs.Glob(source, "*"+upSuffix)
	if err != nil {
		return nil, err
	}
	downFiles, err := fs.Glob(source, "*"+downSuffix)
	if err != nil {
		return nil, err
	}
	if len(files) != len(downFiles) {
		return nil, errors.New("every migration needs both an up and a down file")
	}

	migrations := make([]Migration, 0, len(files))
	for _, file := range files {
		name := strings.TrimSuffix(file, upSuffix)
		up, err := fs.ReadFile(source, file)
		if err != nil {
			return nil, err
		}
		down, err := fs.ReadFile(source, name+downSuffix)
		if err != nil {
			return nil, err
		}
		migrations = append(migrations, Migration{Name: name, Up: string(up), Down: string(down)})
	}

	sort.Slice(migrations, func(i, j int) bool { return migrations[i].Name < migrations[j].Name })
	return migrations, nil
}

func Create(dir, name string, now time.Time) ([]string, error) {
	name = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", "_"))
	if !validName.MatchString(name) {
		return nil, fmt.Errorf("invalid migration name %q", name)
	}

	up, down := "SELECT 1;\n", "SELECT 1;\n"
	if match := createTable.FindStringSubmatch(name); match != nil {
		up = fmt.Sprintf(`CREATE TABLE %s (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
`, match[1])
		down = fmt.Sprintf("DROP TABLE IF EXISTS %s;\n", match[1])
	}

	base := filepath.Join(dir, now.Format("20060102150405")+"_"+name)
	contents := []struct{ path, sql string }{{base + upSuffix, up}, {base + downSuffix, down}}
	paths := make([]string, 0, len(contents))
	for _, content := range contents {
		if err := os.WriteFile(content.path, []byte(content.sql), 0o644); err != nil {
			return nil, err
		}
		paths = append(paths, content.path)
	}
	return paths, nil
}
