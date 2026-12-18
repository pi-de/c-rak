
package config

import "gopkg.in/ini.v1"

type Config struct {
	DatabasePath string
	Host         string
	Port         int
	TLSCert      string
	TLSKey       string
}

func LoadConfig() (*Config, error) {
	file, err := ini.Load("./internal/config/config.ini")
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		DatabasePath: file.Section("database").Key("path").String(),
		Host:         file.Section("server").Key("host").String(),
		Port:         file.Section("server").Key("port").MustInt(255),
		TLSCert: file.Section("tls").Key("cert").String(),
		TLSKey:  file.Section("tls").Key("key").String(),
	}

	return cfg, nil
}
