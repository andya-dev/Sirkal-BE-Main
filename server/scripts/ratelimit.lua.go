package scripts

const RateLimitLua = `
-- KEYS[1] = key
-- ARGV[1] = capacity
-- ARGV[2] = refill_rate (tokens per second)
-- ARGV[3] = now (unix timestamp)
-- ARGV[4] = requested tokens (usually 1)

local data = redis.call("HMGET", KEYS[1], "tokens", "last")
local tokens = tonumber(data[1])
local last = tonumber(data[2])

if tokens == nil then
  tokens = tonumber(ARGV[1])
  last = tonumber(ARGV[3])
end

local delta = math.max(0, tonumber(ARGV[3]) - last)
local refill = delta * tonumber(ARGV[2])
tokens = math.min(tonumber(ARGV[1]), tokens + refill)

if tokens < tonumber(ARGV[4]) then
  redis.call("HMSET", KEYS[1], "tokens", tokens, "last", ARGV[3])
  redis.call("EXPIRE", KEYS[1], 60)
  return 0
end

tokens = tokens - tonumber(ARGV[4])
redis.call("HMSET", KEYS[1], "tokens", tokens, "last", ARGV[3])
redis.call("EXPIRE", KEYS[1], 60)
return 1
`
