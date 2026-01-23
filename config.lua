-- config.lua
-- Dynamic rate limiting rules based on client IP and headers

function get_limits(ip)
    -- Local machine gets high limits
    if ip == "127.0.0.1" or ip == "::1" then
        return 1000, 100
    end
    
    -- Known premium clients
    local premium_ips = {
        ["192.168.1.100"] = true,
        ["10.0.0.50"] = true,
    }
    
    if premium_ips[ip] then
        return 100, 10  -- capacity, rate per second
    end
    
    -- Default: free tier
    return 10, 1
end

function should_block(ip)
    -- Never block localhost
    if ip == "127.0.0.1" or ip == "::1" then
        return false
    end
    return false
end
