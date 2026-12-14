package cmd

import (
	"testing"

	"github.com/open-crypto-broker/crypto-broker-cli-go/internal/constant"
	"github.com/spf13/cobra"
)

func TestSignCertificateKeyFlags(t *testing.T) {
	for _, test := range []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{name: "raw key with CA", args: []string{"--csr=request.pem", "--caCert=ca.pem", "--caKey=key.pem"}},
		{name: "KMS without local CA or key", args: []string{"--csr=request.pem", "--keyId=signing_key"}},
		{name: "missing CSR", args: []string{"--keyId=signing_key"}, wantErr: true},
		{name: "missing signing key", args: []string{"--csr=request.pem"}, wantErr: true},
		{name: "raw key without CA", args: []string{"--csr=request.pem", "--caKey=key.pem"}, wantErr: true},
		{name: "CA without raw key", args: []string{"--csr=request.pem", "--caCert=ca.pem"}, wantErr: true},
		{name: "KMS with local CA", args: []string{"--csr=request.pem", "--keyId=signing_key", "--caCert=ca.pem"}, wantErr: true},
		{name: "KMS with raw key", args: []string{"--csr=request.pem", "--keyId=signing_key", "--caKey=key.pem"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			cmd := &cobra.Command{}

			for _, name := range []string{constant.KeywordFlagFilePathCSR, constant.KeywordFlagFilePathCACert, constant.KeywordFlagFilePathSigningKey, constant.KeywordFlagKeyID} {
				flag := signCertificateCmd.Flags().Lookup(name)
				cmd.Flags().String(name, flag.DefValue, flag.Usage)
				cmd.Flags().Lookup(name).Annotations = flag.Annotations
			}

			err := cmd.ParseFlags(test.args)

			if err == nil {
				err = cmd.ValidateRequiredFlags()
			}

			if err == nil {
				err = cmd.ValidateFlagGroups()
			}

			if (err != nil) != test.wantErr {
				t.Fatalf("flag validation error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}
