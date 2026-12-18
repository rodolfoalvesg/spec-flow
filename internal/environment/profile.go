package environment

import (
	"errors"
	"io"
	"os"
	"regexp"
	"strings"

	httpexecutor "flowspec/internal/executor/http"
	"flowspec/internal/manifest"
	"flowspec/internal/security"

	"go.yaml.in/yaml/v3"
)

var ErrProfile = errors.New("perfil de ambiente inválido")

type Profile struct {
	RedactPointers []string          `yaml:"redact_pointers"`
	Name           string            `yaml:"name"`
	BaseURL        string            `yaml:"base_url"`
	Headers        map[string]string `yaml:"headers"`
	Allowed        []string          `yaml:"allowed_secrets"`
	Disposable     bool              `yaml:"disposable"`
	AllowPrivate   bool              `yaml:"allow_private"`
	AllowLoopback  bool              `yaml:"allow_loopback"`
}

func Load(path string) (Profile, error) {
	f, err := os.Open(path)
	if err != nil {
		return Profile{}, err
	}

	defer f.Close()

	return Parse(f)
}

func Parse(r io.Reader) (Profile, error) {
	raw, err := io.ReadAll(io.LimitReader(r, manifest.MaxBytes+1))
	if err != nil || len(raw) > manifest.MaxBytes {
		return Profile{}, ErrProfile
	}

	d := yaml.NewDecoder(strings.NewReader(string(raw)))
	d.KnownFields(true)

	var p Profile
	if d.Decode(&p) != nil || d.Decode(new(yaml.Node)) != io.EOF || p.Name == "" {
		return Profile{}, ErrProfile
	}

	if _, _, err := httpexecutor.ParseTarget(p.BaseURL); err != nil {
		return Profile{}, ErrProfile
	}

	for _, path := range p.RedactPointers {
		if !security.ValidPointer(path) {
			return Profile{}, ErrProfile
		}
	}

	return p, nil
}

var secretName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)

func (p Profile) Secrets() (map[string]string, error) {
	result := map[string]string{}

	for _, name := range p.Allowed {
		if !secretName.MatchString(name) {
			return nil, ErrProfile
		}

		if value, ok := os.LookupEnv(name); ok && value != "" {
			result[name] = value
		}
	}

	return result, nil
}

func (p Profile) Target(headers map[string]string) httpexecutor.Environment {
	return httpexecutor.Environment{BaseURL: p.BaseURL, Headers: headers, AllowLoopback: p.AllowLoopback, AllowPrivate: p.AllowPrivate}
}
