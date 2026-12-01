package gonfig

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFinder_Find(t *testing.T) {
	configFile, err := os.CreateTemp("", "gonfig-file-finder-test-*.toml")
	require.NoError(t, err)

	defer func() {
		_ = os.Remove(configFile.Name())
	}()

	dir, err := os.MkdirTemp("", "gonfig-file-finder-test")
	require.NoError(t, err)

	defer func() {
		_ = os.RemoveAll(dir)
	}()

	fooFile, err := os.Create(filepath.Join(dir, "foo.toml"))
	require.NoError(t, err)

	_, err = os.Create(filepath.Join(dir, "bar.toml"))
	require.NoError(t, err)

	type expected struct {
		error bool
		path  string
	}

	testCases := []struct {
		desc       string
		basePaths  []string
		configFile string
		expected   expected
	}{
		{
			desc:       "not found: no config file",
			configFile: "",
			expected:   expected{path: ""},
		},
		{
			desc:       "not found: no config file, no other paths available",
			configFile: "",
			basePaths:  []string{"/my/path/gonfig", "$HOME/my/path/gonfig", "./my-gonfig"},
			expected:   expected{path: ""},
		},
		{
			desc:       "not found: with non existing config file",
			configFile: "/my/path/config.toml",
			expected:   expected{path: ""},
		},
		{
			desc:       "found: with config file",
			configFile: configFile.Name(),
			expected:   expected{path: configFile.Name()},
		},
		{
			desc:       "found: no config file, first base path",
			configFile: "",
			basePaths:  []string{filepath.Join(dir, "foo"), filepath.Join(dir, "bar")},
			expected:   expected{path: fooFile.Name()},
		},
		{
			desc:       "found: no config file, base path",
			configFile: "",
			basePaths:  []string{"/my/path/gonfig", "$HOME/my/path/gonfig", filepath.Join(dir, "foo")},
			expected:   expected{path: fooFile.Name()},
		},
		{
			desc:       "device falls back to regular file",
			configFile: os.DevNull,
			basePaths:  []string{filepath.Join(dir, "foo")},
			expected:   expected{path: fooFile.Name()},
		},
		{
			desc:       "directory falls back to regular file",
			configFile: dir,
			basePaths:  []string{filepath.Join(dir, "foo")},
			expected:   expected{path: fooFile.Name()},
		},
		{
			desc:       "found: config file over base path",
			configFile: configFile.Name(),
			basePaths:  []string{filepath.Join(dir, "foo"), filepath.Join(dir, "bar")},
			expected:   expected{path: configFile.Name()},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			finder := Finder{
				BasePaths:  test.basePaths,
				Extensions: []string{"toml", "yaml", "yml"},
			}

			path, err := finder.Find(test.configFile)

			if test.expected.error {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, test.expected.path, path)
			}
		})
	}
}

func TestFindFileEnvironmentExpansion(t *testing.T) {
	const variable = "GONFIG_TEST_FILE_PREFIX"
	t.Setenv(variable, "")
	dir := t.TempDir()
	config := filepath.Join(dir, "config.yml")
	fallback := filepath.Join(dir, "fallback.yml")
	require.NoError(t, os.WriteFile(config, nil, 0o600))
	require.NoError(t, os.WriteFile(fallback, nil, 0o600))

	candidate := filepath.Join(dir, "${"+variable+"}config.yml")
	path, err := findFile([]string{candidate}, true)
	require.NoError(t, err)
	assert.Equal(t, config, path)

	require.NoError(t, os.Unsetenv(variable))
	path, err = findFile([]string{candidate, fallback}, false)
	require.NoError(t, err)
	assert.Equal(t, fallback, path)

	path, err = findFile([]string{candidate}, true)
	var pathErr *os.PathError
	require.ErrorAs(t, err, &pathErr)
	assert.Equal(t, candidate, pathErr.Path)
	require.ErrorContains(t, pathErr.Err, variable)
	assert.Empty(t, path)
}

func TestFinder_getPaths(t *testing.T) {
	testCases := []struct {
		desc       string
		basePaths  []string
		configFile string
		expected   []string
	}{
		{
			desc:       "no config file",
			basePaths:  []string{"/etc/gonfig/gonfig", "$HOME/.config/gonfig", "./gonfig"},
			configFile: "",
			expected: []string{
				"/etc/gonfig/gonfig.toml",
				"/etc/gonfig/gonfig.yaml",
				"/etc/gonfig/gonfig.yml",
				"$HOME/.config/gonfig.toml",
				"$HOME/.config/gonfig.yaml",
				"$HOME/.config/gonfig.yml",
				"./gonfig.toml",
				"./gonfig.yaml",
				"./gonfig.yml",
			},
		},
		{
			desc:       "with config file",
			basePaths:  []string{"/etc/gonfig/gonfig", "$HOME/.config/gonfig", "./gonfig"},
			configFile: "/my/path/config.toml",
			expected: []string{
				"/my/path/config.toml",
				"/etc/gonfig/gonfig.toml",
				"/etc/gonfig/gonfig.yaml",
				"/etc/gonfig/gonfig.yml",
				"$HOME/.config/gonfig.toml",
				"$HOME/.config/gonfig.yaml",
				"$HOME/.config/gonfig.yml",
				"./gonfig.toml",
				"./gonfig.yaml",
				"./gonfig.yml",
			},
		},
	}

	for _, test := range testCases {
		test := test
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			finder := Finder{
				BasePaths:  test.basePaths,
				Extensions: []string{"toml", "yaml", "yml"},
			}
			paths := finder.getPaths(test.configFile)

			assert.Equal(t, test.expected, paths)
		})
	}
}
