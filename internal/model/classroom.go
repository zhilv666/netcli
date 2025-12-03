package model

type ClassRoom struct {
	ID      string `mapstructure:"id"`
	Name    string `mapstructure:"name"`
	Addr    string `mapstructure:"addr"`
	Mask    string `mapstructure:"mask"`
	Gateway string `mapstructure:"gateway"`
}
