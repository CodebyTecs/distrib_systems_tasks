package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const WEEK = "03"

func TestGatewayConfig(t *testing.T) {
	root, err := findProjectRoot()
	if err != nil {
		t.Fatalf("cannot determine project root: %v", err)
	}

	confPath := filepath.Join(root, "weeks", "week-"+WEEK, "infra", "nginx.conf")

	if _, err := os.Stat(confPath); os.IsNotExist(err) {
		t.Fatalf("Создайте конфиг Nginx: %s", confPath)
	}

	data, err := os.ReadFile(confPath)
	if err != nil {
		t.Fatalf("cannot read nginx config: %v", err)
	}
	text := string(data)

	v, err := loadVariant(root, WEEK)
	if err != nil {
		t.Fatalf("cannot load variant: %v", err)
	}

	gateway := v["gateway"].(map[string]interface{})
	routes := gateway["routes"].([]interface{})
	firstRoute := routes[0].(map[string]interface{})
	route := firstRoute["path"].(string)

	if !strings.Contains(text, route) {
		t.Fatalf("В конфиге должен быть маршрут для вашего ресурса.")
	}
}

func loadVariant(root, week string) (map[string]interface{}, error) {
	path := filepath.Join(
		root,
		"variants",
		"433",
		"s19",
		"week-"+week+".json",
	)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var v map[string]interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}

	return v, nil
}

func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	root := filepath.Dir(filepath.Dir(filepath.Dir(dir)))

	return root, nil
}
