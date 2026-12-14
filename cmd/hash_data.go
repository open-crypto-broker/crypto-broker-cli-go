package cmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/open-crypto-broker/crypto-broker-cli-go/internal/clog"
	"github.com/open-crypto-broker/crypto-broker-cli-go/internal/command"
	"github.com/open-crypto-broker/crypto-broker-cli-go/internal/constant"
	"github.com/open-crypto-broker/crypto-broker-cli-go/internal/flags"
	"github.com/open-crypto-broker/crypto-broker-cli-go/internal/otel"
	cryptobroker "github.com/open-crypto-broker/crypto-broker-client-go"
	"github.com/spf13/cobra"
)

func init() {
	hashDataCmd.Flags().StringVarP(&flags.Profile, constant.KeywordFlagProfile, "", "Default", "Specify profile to be used")
	hashDataCmd.Flags().StringVarP(&flags.OutputFormat, constant.KeywordFlagOutputFormat, "", "hex", "Specify hash output format: hex or raw")
	hashDataCmd.Flags().StringVarP(&flags.OutputBytes, constant.KeywordFlagOutputBytes, "", "", "Specify SHAKE output length in bytes (defaults to the profile minimum)")
	hashDataCmd.Flags().IntVarP(&flags.Loop, constant.KeywordFlagLoop, "", constant.NoLoopFlagValue,
		fmt.Sprintf("Specify delay for loop in milliseconds (%d-%d)", constant.MinLoopFlagValue, constant.MaxLoopFlagValue))
}

func hashOutputBytes(cmd *cobra.Command) (*uint32, error) {
	if !cmd.Flags().Changed(constant.KeywordFlagOutputBytes) {
		return nil, nil
	}
	size, err := strconv.ParseUint(flags.OutputBytes, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid --output-bytes %q: expected an unsigned 32-bit decimal integer", flags.OutputBytes)
	}
	return new(uint32(size)), nil
}

var hashDataCmd = &cobra.Command{
	Use:   "hash-data SLICE_OF_BYTES_TO_BE_HASHED",
	Short: "Hash sends hashing request to crypto broker.",
	Args:  cobra.ExactArgs(1),
	PreRun: func(cmd *cobra.Command, args []string) {
		if err := flags.ValidateFlagLoop(flags.Loop); err != nil {
			slog.Error("Invalid loop flag value", "error", err)
			panic(err)
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		outputBytes, err := hashOutputBytes(cmd)
		if err != nil {
			slog.Error("Invalid output bytes flag value", "error", err)
			panic(err)
		}

		ctx := cmd.Context()
		logger := clog.SetupGlobalLogger(ctx)

		tracerProvider, err := otel.NewTracerProvider(ctx, logger)
		if err != nil {
			logger.Error("Failed to initialize tracer provider", "error", err)
			panic(err)
		}

		// Shutdown function that ensures proper cleanup
		shutdownTracer := func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := tracerProvider.Shutdown(shutdownCtx); err != nil {
				logger.Warn("Failed to shutdown tracer provider", "error", err)
			}
		}
		defer shutdownTracer()

		lib, err := cryptobroker.NewLibrary(ctx)
		if err != nil {
			shutdownTracer()
			logger.Error("Failed to initialize library", "error", err)
			panic(err)
		}

		hashCommand, err := command.NewHashData(ctx, lib, logger, tracerProvider)
		if err != nil {
			shutdownTracer()
			logger.Error("Failed to initialize hash command", "error", err)
			panic(err)
		}

		err = hashCommand.Run(ctx, []byte(args[0]), flags.OutputFormat, flags.Profile, flags.Loop, outputBytes)
		if err != nil && !errors.Is(err, cryptobroker.ErrCircuitOpen) {
			shutdownTracer()
			logger.Error("Failed to run hash command", "error", err)
			panic(err)
		}
	},
}
