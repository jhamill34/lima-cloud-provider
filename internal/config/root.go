package config

import "github.com/spf13/viper"

type Config struct {
	Server  Server  `yaml:"server"`
	Lima    Lima    `yaml:"lima"`
	Ansible Ansible `yaml:"ansible"`
}

type Server struct {
	Port int `yaml:"port"`
}

type Lima struct {
	TemplateDir    string     `yaml:"template_dir"`
	AvailablePools []LimaPool `yaml:"available_pools"`
}

type LimaPool struct {
	Name string `yaml:"name"`
	Min  int    `yaml:"min"`
	Max  int    `yaml:"max"`
}

type Ansible struct {
	SshConfig     string `yaml:"ssh_config"`
	PlaybookFile  string `yaml:"playbook_file"`
	JoinTokenFile string `yaml:"join_token_file"`
}

func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	err := viper.ReadInConfig()
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = viper.Unmarshal(&cfg)

	return &cfg, nil
}
