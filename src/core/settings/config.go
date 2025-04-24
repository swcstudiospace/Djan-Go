package settings

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
)

func LoadConfig(path string) (Config, error) {
	config := DefaultConfig()

	data, err := ioutil.ReadFile(path)
	if err != nil {
		return config, fmt.Errorf("failed to read config file: %v", err)
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return config, fmt.Errorf("failed to parse config file: %v", err)
	}

	return config, nil
}

func (c *Config) ToMap() map[string]interface{} {
	data, _ := json.Marshal(c)
	result := make(map[string]interface{})
	json.Unmarshal(data, &result)
	return result
}
