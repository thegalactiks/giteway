package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	ServeConfig   ServeConfig   `json:"serve" yaml:"serve"`
	LoggingConfig LoggingConfig `json:"logging" yaml:"logging"`
	GithubConfig  GithubConfig  `json:"github" yaml:"github"`
}

type ServeConfig struct {
	BaseUrl string `json:"base_url" yaml:"base_url"`
	Port    int    `json:"port" yaml:"port"`
	Cors    struct {
		Enabled          bool     `json:"enabled" yaml:"enabled"`
		AllowOrigins     []string `json:"allowed_origins" yaml:"allowed_origins"`
		AllowedMethods   []string `json:"allowed_methods" yaml:"allowed_methods"`
		AllowHeaders     []string `json:"allow_headers" yaml:"allow_headers"`
		ExposeHeaders    []string `json:"expose_headers" yaml:"expose_headers"`
		AllowCredentials bool     `json:"allow_credentials" yaml:"allow_credentials"`
	} `json:"cors" yaml:"cors"`
	// Timeout is the request timeout in milliseconds.
	Timeout int64 `json:"timeout" yaml:"timeout"`
}

type LoggingConfig struct {
	Level       int8   `json:"level"`
	Encoding    string `json:"encoding"`
	Development bool   `json:"development"`
}

type GithubInstallation struct {
	ID int64 `json:"id" yaml:"id"`
}

type GithubConfig struct {
	PrivateKeyPath string `json:"private_key_path" yaml:"private_key_path"`
	AppID          int64  `json:"app_id" yaml:"app_id"`

	Installations map[string]GithubInstallation `json:"installations" yaml:"installations"`
}

var _defaultPrefix = "GITEWAY_"

// keysWithoutDefault are the settings absent from defaultConfig.
var keysWithoutDefault = []string{"serve.base_url", "github.private_key_path", "github.app_id"}

// envKeys maps environment variable names, without prefix, to config keys.
// Replacing "_" by "." is not enough, as keys can contain underscores.
func envKeys() map[string]string {
	keys := keysWithoutDefault
	for key := range defaultConfig {
		keys = append(keys, key)
	}

	envs := make(map[string]string, len(keys))
	for _, key := range keys {
		envs[strings.ToUpper(strings.ReplaceAll(key, ".", "_"))] = key
	}

	return envs
}

// installationOwner returns the owner in GITHUB_INSTALLATIONS_<OWNER>_ID.
func installationOwner(name string) (string, bool) {
	owner, ok := strings.CutPrefix(name, "GITHUB_INSTALLATIONS_")
	if !ok {
		return "", false
	}
	owner, ok = strings.CutSuffix(owner, "_ID")

	return owner, ok && owner != ""
}

func transformEnv(envs map[string]string) func(string, string) (string, any) {
	return func(name, value string) (string, any) {
		name = strings.TrimPrefix(name, _defaultPrefix)

		key, ok := envs[name]
		if !ok {
			// the owner can contain underscores, so it is kept as is
			if owner, ok := installationOwner(name); ok {
				return "github.installations." + strings.ToLower(owner) + ".id", value
			}

			return strings.ReplaceAll(strings.ToLower(name), "_", "."), value
		}

		if _, isList := defaultConfig[key].([]string); isList {
			return key, strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' })
		}

		return key, value
	}
}

func New(configFilePath string) (*Config, error) {
	if configFilePath != "" {
		if _, err := os.Stat(configFilePath); err != nil {
			log.Fatalf("the configuration file has not been found on %s", configFilePath)

			return nil, err
		}
	}

	k := koanf.New(".")

	// load from default config
	err := k.Load(confmap.Provider(defaultConfig, "."), nil)
	if err != nil {
		log.Fatalf("error loading default config: %v", err)
	}

	// load from env
	err = k.Load(env.Provider(".", env.Opt{
		Prefix:        _defaultPrefix,
		TransformFunc: transformEnv(envKeys()),
	}), nil)
	if err != nil {
		log.Printf("error loading config from env: %v", err)
	}

	// load from config file if exist
	if configFilePath != "" {
		path, err := filepath.Abs(configFilePath)
		if err != nil {
			log.Fatalf("failed to get absolute config path for %s: %v", configFilePath, err)
			return nil, err
		}
		if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
			log.Fatalf("error loading config: %v", err)
			return nil, err
		}
	}

	var cfg Config
	if err := k.UnmarshalWithConf("", &cfg, koanf.UnmarshalConf{Tag: "json", FlatPaths: false}); err != nil {
		log.Printf("failed to unmarshal with conf: %v", err)
		return nil, err
	}
	if cfg.ServeConfig.Timeout <= 0 {
		return nil, fmt.Errorf("serve.timeout must be a positive number of milliseconds, got %d", cfg.ServeConfig.Timeout)
	}

	return &cfg, err
}
