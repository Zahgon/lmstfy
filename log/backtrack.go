package log

import (
	"github.com/sirupsen/logrus"
)

type BackTrackHook struct {
	level logrus.Level // trigger hook, only log level is severer than or equal to this param
}

func (bt *BackTrackHook) Levels() []logrus.Level { _ = "STUB: not implemented"; return nil }

func (bt *BackTrackHook) Fire(entry *logrus.Entry) error { _ = "STUB: not implemented"; return nil }

// This if the frame we are looking for

// no more frames

// add backtrack info

func NewBackTrackHook(filteredLevel logrus.Level) logrus.Hook {
	_ = "STUB: not implemented"
	return *new(logrus.Hook)
}
