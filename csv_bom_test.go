package sheetframe

import (
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func TestCSVUTF8BOM(t *testing.T) {
	t.Parallel()
	for _, header := range []string{"name,value", "\"name\",value"} {
		for _, prefix := range []string{"", "\ufeff"} {
			t.Run(prefix+header, func(t *testing.T) {
				// A leading BOM is metadata; a BOM inside a cell is data.
				input := prefix + header + "\r\n\ufeffAli,42\r\n"
				table, err := ReadCSV(iotest.OneByteReader(strings.NewReader(input)))
				if err != nil {
					t.Fatal(err)
				}
				if got := table.Columns(); !reflect.DeepEqual(got, []string{"name", "value"}) {
					t.Fatalf("columns = %q", got)
				}
				if got := table.Records(); !reflect.DeepEqual(got, [][]any{{"\ufeffAli", float64(42)}}) {
					t.Fatalf("records = %#v", got)
				}
			})
		}
	}
}

func TestCSVShortInputs(t *testing.T) {
	for _, tc := range []struct {
		input   string
		wantErr bool
	}{
		{"x", false}, {"x\n", false}, {"", true}, {"\ufeff", true},
		{"\xef", true}, {"\xef\xbb", true},
	} {
		t.Run(tc.input, func(t *testing.T) {
			_, err := ReadCSV(strings.NewReader(tc.input))
			if (err != nil) != tc.wantErr {
				t.Fatalf("ReadCSV(%q) error = %v, wantErr %v", tc.input, err, tc.wantErr)
			}
		})
	}
}
