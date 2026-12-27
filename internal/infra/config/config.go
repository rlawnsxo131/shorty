package config

// @TODO
// flag 로는 config file 위치만 받자
// flag.String("server.addr", "", "server address")
// go run main.go -server.addr=:8080

// configPath := flag.String("config", "", "path to config file")
// flag.Parse()

// @TODO 여기 작업 시작해야함
type Config struct {
}

func Load(configFilePath string) {
	// load config
	// 이거쓰자
	// https://github.com/goccy/go-yaml
}
