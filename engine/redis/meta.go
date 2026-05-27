package redis

import (
	"sync"
)

/**
Record meta info passively. meta info includes:
- namespaces list
- queue list of namespace
*/

type MetaManager struct {
	redis   *RedisInstance
	nsCache map[string]bool // namespace => bool
	qCache  map[string]bool // {namespace}+{queue} => bool
	rwmu    sync.RWMutex
}

func NewMetaManager(redis *RedisInstance) *MetaManager { _ = "STUB: not implemented"; return nil }

func (m *MetaManager) RecordIfNotExist(namespace, queue string) { _ = "STUB: not implemented"; return }

func (m *MetaManager) Remove(namespace, queue string) { _ = "STUB: not implemented"; return }

func (m *MetaManager) ListNamespaces() (namespaces []string, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *MetaManager) ListQueues(namespace string) (queues []string, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *MetaManager) initialize() { _ = "STUB: not implemented"; return }

func (m *MetaManager) Dump() (map[string][]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
