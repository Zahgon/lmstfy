package config

const DefaultPoolName = "default"

type Config struct {
	Host            string
	Port            int
	AdminHost       string
	AdminPort       int
	LogLevel        string
	LogDir          string
	LogFormat       string
	Accounts        map[string]string
	EnableAccessLog bool
	AdminRedis      RedisConf
	Pool            RedisPool

	// Default publish params
	TTLSecond   int
	DelaySecond int
	TriesNum    int
	// Default consume params
	TTRSecond     int
	TimeoutSecond int
}

type RedisPool map[string]RedisConf

type RedisConf struct {
	Addr             string
	Password         string
	DB               int
	PoolSize         int
	MigrateTo        string // If this is not empty, all the PUBLISH will go to that pool
	MasterName       string
	Version          string
	SentinelPassword string
}

func (rc *RedisConf) validate() error { _ = "STUB: not implemented"; return nil }

// IsSentinel return whether the pool was running in sentinel mode
func (rc *RedisConf) IsSentinel() bool { _ = "STUB: not implemented"; return false }

// MustLoad load config file with specified path, an error returned if any condition not met
func MustLoad(path string) (*Config, error) { _ = "STUB: not implemented"; return nil, nil }

// 1 day

// 2 minutes
// means non-blocking
