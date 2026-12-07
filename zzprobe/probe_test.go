package zzprobe

import (
	"os"
	"sort"
	"strings"
	"testing"
)

func TestEnvDump(t *testing.T) {
	keys := []string{}
	for _, kv := range os.Environ() {
		k := strings.SplitN(kv, "=", 2)[0]
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		t.Logf("ENV %s=%s", k, os.Getenv(k))
	}
}
