package cmd

import (
	"testing"

	"github.com/open-crypto-broker/crypto-broker-cli-go/internal/constant"
	"github.com/open-crypto-broker/crypto-broker-cli-go/internal/flags"
)

func TestHashOutputBytes(t *testing.T) {
	flag := hashDataCmd.Flags().Lookup(constant.KeywordFlagOutputBytes)
	oldValue, oldChanged := flags.OutputBytes, flag.Changed
	t.Cleanup(func() { flags.OutputBytes, flag.Changed = oldValue, oldChanged })
	for _, tt := range []struct {
		name    string
		args    []string
		want    *uint32
		wantErr bool
	}{
		{name: "omitted"},
		{name: "explicit zero", args: []string{"--output-bytes=0"}, want: new(uint32(0))},
		{name: "decimal", args: []string{"--output-bytes", "048"}, want: new(uint32(48))},
		{name: "server checks range", args: []string{"--output-bytes=4294967295"}, want: new(uint32(4294967295))},
		{name: "overflow", args: []string{"--output-bytes=4294967296"}, wantErr: true},
		{name: "negative", args: []string{"--output-bytes=-1"}, wantErr: true},
		{name: "fraction", args: []string{"--output-bytes=1.5"}, wantErr: true},
		{name: "empty", args: []string{"--output-bytes="}, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			flag.Changed = false
			if err := hashDataCmd.ParseFlags(tt.args); err != nil {
				t.Fatal(err)
			}
			got, err := hashOutputBytes(hashDataCmd)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %t", err, tt.wantErr)
			}
			if (got == nil) != (tt.want == nil) {
				t.Fatalf("output size present = %t, want %t", got != nil, tt.want != nil)
			}
			if got != nil && *got != *tt.want {
				t.Fatalf("output size = %d, want %d", *got, *tt.want)
			}
		})
	}
}
