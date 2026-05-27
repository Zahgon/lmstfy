package engine

const (
	KindRedis     = "redis"
	KindMigration = "migration"
)

var engines = make(map[string]map[string]Engine)

func GetEngineByKind(kind, pool string) Engine { _ = "STUB: not implemented"; return *new(Engine) }

func GetPoolsByKind(kind string) []string { _ = "STUB: not implemented"; return nil }

func GetPools() []string { _ = "STUB: not implemented"; return nil }

func ExistsPool(pool string) bool { _ = "STUB: not implemented"; return false }

func GetEngine(pool string) Engine { _ = "STUB: not implemented"; return *new(Engine) }

func Register(kind, pool string, e Engine) { _ = "STUB: not implemented"; return }

func Shutdown() { _ = "STUB: not implemented"; return }
