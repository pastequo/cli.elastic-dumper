package config

import "fmt"

type Config struct {
	Logs    Logger
	Kibana  Kibana
	File    File
	Elastic Elastic
}

type Kibana struct {
	URL            string
	Cookie         string
	OsdXsrfHeader  string
	BatchSize      int
	ScrollDuration string
}

func (k Kibana) String() string {
	cookieSet := k.Cookie != ""

	return fmt.Sprintf("url: %s, cookieSet: %v, osd-xsrf header: %s", k.URL, cookieSet, k.OsdXsrfHeader)
}

type Logger struct {
	Level   int
	Encoder EncoderType
}

type EncoderType string

const (
	EncoderTypeJson    EncoderType = "json"
	EncoderTypeConsole EncoderType = "console"
)

type File struct {
	BatchSize int
}

type Elastic struct {
	User     string
	Password string
	URL      string
	CaCert   string
}
