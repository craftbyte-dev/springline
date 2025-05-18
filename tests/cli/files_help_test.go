package cli_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
	"github.com/craftbyte-dev/springline/config"
)

// jsonFields lists every field of a bridge file by its dotted JSON name.
func jsonFields(t reflect.Type, prefix string) []string {
	var out []string
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name := strings.Split(f.Tag.Get("json"), ",")[0]
		if name == "" {
			continue
		}
		full := prefix + name
		ft := f.Type
		for ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		if ft.Kind() == reflect.Struct {
			out = append(out, jsonFields(ft, full+".")...)
		} else {
			out = append(out, full)
		}
	}
	return out
}

func TestHelpFilesNamesEveryField(t *testing.T) {
	r := run("help", "files")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	fields := jsonFields(reflect.TypeOf(config.File{}), "")
	if len(fields) < 30 {
		t.Fatalf("only %d fields found", len(fields))
	}
	for _, f := range fields {
		last := f[strings.LastIndex(f, ".")+1:]
		if !strings.Contains(r.out, f) && !strings.Contains(r.out, last) {
			t.Errorf("help files does not mention %s", f)
		}
	}
	if !strings.Contains(run("help").out, "springline help files the bridge file") {
		t.Error("the overview should point to help files")
	}
}
