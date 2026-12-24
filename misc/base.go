package misc

import (
	"github.com/moechs/gocommon/config"
	"github.com/moechs/gocommon/config/parser"
)

func InitConfig(configFile string) {
	yamlParser := parser.NewYamlParser(configFile)
	yamlParser.Parse()
	Config = config.NewConfig(yamlParser)
	Config.InitDbType().InitMysql().InitRedis()
}
