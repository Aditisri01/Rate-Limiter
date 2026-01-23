package main

import (
	"log"
	"net/http"
	"os"

	"github.com/user/rate-limiter/luaconfig"
	"github.com/user/rate-limiter/middleware"
	"github.com/user/rate-limiter/storage"
)

func main() {
	// Check if Lua config file is specified
	luaConfigPath := os.Getenv("LUA_CONFIG")
	if luaConfigPath == "" {
		luaConfigPath = "./config.lua"
	}

	var store *storage.MemoryStore

	// Try to load Lua config
	if _, err := os.Stat(luaConfigPath); err == nil {
		log.Printf("Loading rate limit rules from %s", luaConfigPath)
		luaConf := luaconfig.NewLuaConfigWithString(loadConfigFile(luaConfigPath))
		store = storage.NewMemoryStoreWithLua(luaConf)
	} else {
		log.Println("Using default rate limit rules (3 capacity, 0 rate)")
		store = storage.NewMemoryStore()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Request allowed"))
	})

	handler := middleware.RateLimit(store)(mux)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}

func loadConfigFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("Failed to read config file: %v", err)
		return ""
	}
	return string(data)
}
