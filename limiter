-- token_bucket.lua
local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local refill_rate = tonumber(ARGV[2])
local now = tonumber(ARGV[3])
local requested = tonumber(ARGV[4])

local token_data = redis.call("HMGET", key, "tokens", "last_time")
local tokens = token_data[1]
local last_time = token_data[2]

if tokens == false or tokens == nil then
	tokens = capacity
	last_time = now
else
	tokens = tonumber(tokens)
	last_time = tonumber(last_time)
	local delta = now - last_time
	tokens = math.min(capacity, tokens + delta * refill_rate)
	last_time = now
end

if tokens >= requested then
	tokens = tokens - requested
	redis.call("HMSET", key, "tokens", tokens, "last_time", last_time)
	return 1
else
	redis.call("HMSET", key, "tokens", tokens, "last_time", last_time)
	return 0
end
