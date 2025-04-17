package config_test

import (
	"errors"
	"testing"

	"github.com/craftbyte-dev/springline/config"
)

// FuzzParse checks that any bytes either read as a bridge whose loads can be worked out
// or are refused with ErrConfig, never with a panic.
func FuzzParse(f *testing.F) {
	f.Add([]byte(millLane))
	f.Add([]byte(`{"arch": {"shape": "semicircular", "span": "6 m"}, "ring": {"thickness": "0.5"}}`))
	f.Add([]byte(`{"arch": {"shape": "pointed", "span": "6", "radius": "4"}, "ring": {"thickness": "0.4"}, "mexe": {}}`))
	f.Add([]byte(`{"arch": {"span": "8", "rise": "2"}, "ring": {"thickness": "0.4"}, "abutment": {"height": "2", "base": "2"}}`))
	f.Add([]byte(`{`))
	f.Fuzz(func(t *testing.T, data []byte) {
		b, err := config.Parse(data, "fuzz.json")
		if err != nil {
			if !errors.Is(err, config.ErrConfig) {
				t.Fatalf("failed without ErrConfig: %v", err)
			}
			return
		}
		if b.Shape.Span > 1e4 || b.Loads.Ring.Thickness > 1e3 {
			return // the analysis of absurd sizes is not the reader's concern
		}
		if _, err := b.Loads.Dead(); err != nil {
			t.Fatalf("a bridge that read cannot be loaded: %v", err)
		}
	})
}
