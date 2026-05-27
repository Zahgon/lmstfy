package uuid

import (
	"math/rand"
	"sync"
	"time"
)

const JobIDV1 = 1

// Use pool to avoid concurrent access for rand.Source
var entropyPool = sync.Pool{
	New: func() interface{} {
		return rand.New(rand.NewSource(time.Now().UnixNano()))
	},
}

// Generate Unique ID
// Currently using ULID, this maybe conflict with other process with very low possibility
func GenUniqueID() string { _ = "STUB: not implemented"; return "" }

// GenJobIDWithVersion generates a job ID with version prefix and delaySecond.
// For the legacy version 0 job ID, the version prefix is not included,
// we use the version prefix to distinguish different job payload format.
//
// Use the last four bytes of the 16-byte's ULID to store the delaySecond.
// The last fours bytes was some random value in ULID, so changing that value won't
// affect anything except randomness.
func GenJobIDWithVersion(version int, delaySecond uint32) string {
	_ = "STUB: not implemented"
	return ""
}

// Encode the delayHour in littleEndian and store at the last four bytes

// legacy version is 0, it doesn't include version prefix in the id

func ElapsedMilliSecondFromUniqueID(s string) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func ExtractDelaySecondFromUniqueID(s string) (uint32, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func extractJobID(s string) (string, int) { _ = "STUB: not implemented"; return "", 0 }

func ExtractJobIDVersion(s string) int { _ = "STUB: not implemented"; return 0 }
