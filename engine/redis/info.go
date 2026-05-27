package redis

type RedisInfo struct {
	MemUsed   int64 // used_memory
	MemMax    int64 // maxmemory
	NKeys     int64 // total keys
	NExpires  int64 // keys with TTL
	NClients  int64 // connected_clients
	NBlocking int64 // blocked_clients
}

func GetRedisInfo(redis *RedisInstance) *RedisInfo { _ = "STUB: not implemented"; return nil }

func parseColonSeparatedKV(str string) (key string, value int64, err error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}

func parseEqualSeparatedKV(str string) (key string, value int64, err error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}

func RedisInstanceMonitor(redis *RedisInstance) { _ = "STUB: not implemented"; return }
