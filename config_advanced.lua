-- config_advanced.lua
-- Advanced rate limiting with time-based and request-based rules

function get_tier(ip)
    -- Determine client tier
    local premium_ips = {
        ["192.168.1.100"] = "premium",
        ["10.0.0.50"] = "premium",
    }
    
    if premium_ips[ip] then
        return "premium"
    end
    return "free"
end

function get_limits(ip)
    local tier = get_tier(ip)
    
    if tier == "premium" then
        return 500, 50  -- 500 burst, 50 per sec
    else
        return 20, 2    -- 20 burst, 2 per sec
    end
end

function should_alert(ip, violations)
    -- Alert if free tier exceeds limits 10+ times
    local tier = get_tier(ip)
    
    if tier == "free" and violations > 10 then
        return true
    end
    
    return false
end

function should_block(ip)
    -- Block clients with too many violations
    local tier = get_tier(ip)
    
    if tier == "free" then
        return false  -- Never permanently block
    end
    
    return false
end
