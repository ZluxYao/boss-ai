package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Address        string `json:"address"`
	CollectorToken string `json:"collectorToken"`
	DataDir        string `json:"-"`
}

func Load() (Config, error) {
	dataDir := os.Getenv("BOSS_AI_DATA_DIR")
	if dataDir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return Config{}, fmt.Errorf("获取配置目录: %w", err)
		}
		dataDir = filepath.Join(base, "BossAI")
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return Config{}, fmt.Errorf("创建配置目录: %w", err)
	}

	path := filepath.Join(dataDir, "config.json")
	config := Config{Address: "127.0.0.1:17890", DataDir: dataDir}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &config); err != nil {
			return Config{}, fmt.Errorf("读取配置: %w", err)
		}
		config.DataDir = dataDir
	} else if !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("读取配置文件: %w", err)
	}

	if config.CollectorToken == "" {
		config.CollectorToken = randomToken()
		data, _ := json.MarshalIndent(config, "", "  ")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return Config{}, fmt.Errorf("保存配置: %w", err)
		}
	}
	return config, nil
}

func randomToken() string {
	buffer := make([]byte, 24)
	if _, err := rand.Read(buffer); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buffer)
}
