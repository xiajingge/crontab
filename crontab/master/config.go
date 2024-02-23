package master

import (
	"encoding/json"
	"os"
)

// G_config 单例配置对象
var G_config *Config

type Config struct {
	APIPort         int      `json:"api_port"`
	APIReadTimeout  int      `json:"api_read_timeout"`
	APIWriteTimeout int      `json:"api_write_timeout"`
	EtcdEndPoint    []string `json:"etcd_end_point"`
	EtcdDialTimeout int      `json:"etcd_dial_timeout"`
	WebRoot         string   `json:"web_root"`
}

// InitConfig 加载配置
func InitConfig(filePath string) (err error) {
	var config Config
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	err = json.Unmarshal(bytes, &config)
	if err != nil {
		return
	}

	G_config = &config
	return
}
