package config

import (
	"github.com/orlangure/gnomock"
)

type PresetConfigForTest struct {
	*Config
	containers []*gnomock.Container
}

func CreatePresetForTest(version string, pools ...string) (*PresetConfigForTest, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (presetConfig *PresetConfigForTest) Destroy() { _ = "STUB: not implemented"; return }
