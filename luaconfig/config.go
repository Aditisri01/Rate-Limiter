package luaconfig

import (
	"fmt"
	"log"

	lua "github.com/yuin/gopher-lua"
)

type LuaConfig struct {
	script string
}

// NewLuaConfigWithString creates config from Lua script string
func NewLuaConfigWithString(script string) *LuaConfig {
	L := lua.NewState()
	defer L.Close()

	if err := L.DoString(script); err != nil {
		log.Printf("Failed to load Lua script: %v", err)
		return &LuaConfig{script: ""}
	}

	return &LuaConfig{script: script}
}

// GetLimits returns capacity and rate for a given client IP
func (lc *LuaConfig) GetLimits(clientIP string) (capacity, rate int, err error) {
	if lc.script == "" {
		return 0, 0, fmt.Errorf("no Lua script loaded")
	}

	// Create new Lua state for thread-safe execution
	L := lua.NewState()
	defer L.Close()

	// Load the script
	if err := L.DoString(lc.script); err != nil {
		return 0, 0, err
	}

	// Call get_limits function
	fn := L.GetGlobal("get_limits")
	if fn.Type() == lua.LTNil {
		return 0, 0, fmt.Errorf("get_limits function not defined in Lua")
	}

	err = L.CallByParam(lua.P{
		Fn:      fn,
		NRet:    2,
		Protect: true,
	}, lua.LString(clientIP))

	if err != nil {
		return 0, 0, fmt.Errorf("failed to call get_limits: %w", err)
	}

	// Get return values
	if L.GetTop() < 2 {
		return 0, 0, fmt.Errorf("get_limits did not return 2 values")
	}

	capacityLN := L.ToNumber(-2)
	rateLN := L.ToNumber(-1)

	return int(capacityLN), int(rateLN), nil
}

// ShouldBlock checks if client should be blocked
func (lc *LuaConfig) ShouldBlock(clientIP string) (bool, error) {
	if lc.script == "" {
		return false, fmt.Errorf("no Lua script loaded")
	}

	L := lua.NewState()
	defer L.Close()

	if err := L.DoString(lc.script); err != nil {
		return false, err
	}

	// Check if function exists
	fn := L.GetGlobal("should_block")
	if fn.Type() == lua.LTNil {
		return false, nil // Function not defined, allow by default
	}

	err := L.CallByParam(lua.P{
		Fn:      fn,
		NRet:    1,
		Protect: true,
	}, lua.LString(clientIP))

	if err != nil {
		return false, fmt.Errorf("failed to call should_block: %w", err)
	}

	result := lua.LVAsBool(L.ToTable(-1))
	return result, nil
}
