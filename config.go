package main

import (
	"errors"

	flag "github.com/spf13/pflag"
	"github.com/spf13/viper"
)

type Config struct {
	Config_Dir               string `mapstructure:"CONFIG_DIR"`
	Listen_Address           string `mapstructure:"LISTEN_ADDRESS"`
	Influx_URL               string `mapstructure:"INFLUX_URL"`
	Influx_Token             string `mapstructure:"INFLUX_TOKEN"`
	Influx_Bucket            string `mapstructure:"INFLUX_BUCKET"`
	Influx_Bucket_Rapid_Wind string `mapstructure:"INFLUX_BUCKET_RAPID_WIND"`
	Buffer                   int
	Verbose                  bool
	Debug                    bool
	Noop                     bool
	Rapid_Wind               bool `mapstructure:"RAPID_WIND"`
}

// LoadConfig reads <path>/<name>.yml, then environment variables
// prefixed with <name>, then the command line flags in args, each
// overriding the one before.
func LoadConfig(path string, name string, args []string) (*Config, error) {
	v := viper.New()
	v.SetDefault("Listen_Address", ":50222")
	v.SetDefault("Influx_URL", "https://localhost:8086/api/v2/write")
	v.SetDefault("Buffer", 10240)

	flags := flag.NewFlagSet(name, flag.ExitOnError)
	flags.String("listen_address", "", "Address to listen for UDP Broadcasts")
	flags.String("influx_url", "", "URL to receive influx metrics")
	flags.String("influx_token", "", "Authentication token for Influx")
	flags.String("influx_bucket", "", "InfluxDB bucket name")
	flags.String("influx_bucket_rapid_wind", "", "InfluxDB bucket name for rapid wind reports")
	flags.Int("buffer", 0, "Max buffer size for the socket io")
	flags.BoolP("verbose", "v", false, "Verbose logging")
	flags.BoolP("debug", "d", false, "Debug logging")
	flags.BoolP("noop", "n", false, "Don't post to influx")
	flags.Bool("rapid_wind", false, "Send rapid wind reports")

	v.AddConfigPath(path)
	v.SetConfigName(name + ".yml")
	v.SetConfigType("yaml")

	v.SetEnvPrefix(name)
	v.AutomaticEnv()

	if err := flags.Parse(args); err != nil {
		return nil, err
	}
	if err := v.BindPFlags(flags); err != nil {
		return nil, err
	}

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, err
		}
	}

	// After the config file is read, so debug set there counts too
	if v.GetBool("debug") {
		v.Set("verbose", true)
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, err
	}
	return &config, nil
}
