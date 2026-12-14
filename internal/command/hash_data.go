package command

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/open-crypto-broker/crypto-broker-cli-go/internal/constant"
	"github.com/open-crypto-broker/crypto-broker-cli-go/internal/otel"
	cryptobrokerclientgo "github.com/open-crypto-broker/crypto-broker-client-go"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	// Import the protobuf types (will be available after regeneration)
	// For now, we'll create the trace context manually
)

// HashData represents command that repeatedly sends hash request to crypto broker and displays its response
type HashData struct {
	logger              *slog.Logger
	cryptoBrokerLibrary *cryptobrokerclientgo.Library
	tracerProvider      *otel.TracerProvider
}

// NewHashData initializes hash command
func NewHashData(ctx context.Context, lib *cryptobrokerclientgo.Library, logger *slog.Logger, tracerProvider *otel.TracerProvider) (*HashData, error) {
	return &HashData{
		logger:              logger,
		cryptoBrokerLibrary: lib,
		tracerProvider:      tracerProvider,
	}, nil
}

// Run executes command logic.
func (command *HashData) Run(ctx context.Context, input []byte, flagOutputFormat string, flagProfile string, flagLoop int, outputBytes *uint32) error {
	defer func() { _ = command.gracefulShutdown() }()

	payload := cryptobrokerclientgo.HashDataPayload{
		Input:       input,
		OutputBytes: outputBytes,
		Profile:     flagProfile,
		Metadata:    nil, // Will be set in hashBytes with trace context
	}

	if flagOutputFormat == "raw" {
		payload.OutputFormat = cryptobrokerclientgo.OutputFormatRaw
	} else {
		payload.OutputFormat = cryptobrokerclientgo.OutputFormatHex
	}

	command.logger.Info("Hashing input", "input", string(input), "profile", flagProfile)

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	if flagLoop >= constant.MinLoopFlagValue && flagLoop <= constant.MaxLoopFlagValue {
		toSleep, err := time.ParseDuration(fmt.Sprintf("%dms", flagLoop))
		if err != nil {
			panic(err)
		}

		for {
			select {
			case <-c:
				command.logger.Info("Received SIGTERM signal")
				return nil
			default:
				err := command.hashBytes(ctx, payload)
				if err != nil && !errors.Is(err, cryptobrokerclientgo.ErrCircuitOpen) {
					return err
				}

				time.Sleep(toSleep)
			}
		}
	} else {
		err := command.hashBytes(ctx, payload)
		if err != nil && !errors.Is(err, cryptobrokerclientgo.ErrCircuitOpen) {
			return err
		}
		return nil
	}
}

// hashBytes sends hash request through crypto broker library.
// In case of success it displays response and returns nil error, otherwise it returns non-nil error.
// Internally method measures execution time and prints it through logger.
func (command *HashData) hashBytes(ctx context.Context, payload cryptobrokerclientgo.HashDataPayload) error {
	tracer := command.tracerProvider.GetTracer(otel.ServiceName)
	correlationId := ""
	if payload.Metadata != nil && payload.Metadata.TraceContext != nil {
		correlationId = payload.Metadata.TraceContext.CorrelationId
	}

	ctx, span := tracer.Start(ctx, "CLI.HashData",
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			otel.AttributeRpcMethod.String("HashData"),
			otel.AttributeCryptoProfile.String(payload.Profile),
			otel.AttributeCryptoInputSize.Int(len(payload.Input)),
			otel.AttributeCorrelationId.String(correlationId),
		))
	defer span.End()

	ctx = otel.InjectGRPCTraceContext(ctx)

	// Inject trace context into payload metadata
	spanContext := span.SpanContext()
	if payload.Metadata == nil {
		payload.Metadata = &cryptobrokerclientgo.Metadata{
			Id: uuid.New().String(),
		}
	}
	payload.Metadata.TraceContext = &cryptobrokerclientgo.TraceContext{
		TraceId:       spanContext.TraceID().String(),
		SpanId:        spanContext.SpanID().String(),
		TraceFlags:    spanContext.TraceFlags().String(),
		TraceState:    spanContext.TraceState().String(),
		CorrelationId: correlationId,
	}
	timestampHashingStart := time.Now()
	responseBody, err := command.cryptoBrokerLibrary.HashData(ctx, payload)

	if err != nil && !errors.Is(err, cryptobrokerclientgo.ErrCircuitOpen) {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return err
	}

	if responseBody != nil {
		timestampHashingFinish := time.Now()
		durationElapsedHashing := timestampHashingFinish.Sub(timestampHashingStart)

		hashOutputFormat := "hex"
		if responseBody.GetHashValueRaw() != nil {
			hashOutputFormat = "raw"
		}

		span.SetAttributes(
			otel.AttributeCryptoHashAlgorithm.String(responseBody.GetDescriptor_().GetAlgorithm()),
			otel.AttributeCryptoHashOutputSize.Int(len(responseBody.GetHashValueHex())/2+len(responseBody.GetHashValueRaw())),
			otel.AttributeCryptoHashOutputFormat.String(hashOutputFormat),
		)
		span.SetStatus(codes.Ok, "Hash operation completed successfully")

		command.logger.Info("Hashed response", "response", responseBody)
		command.logger.Info(
			fmt.Sprintf("Data Hashing took %d µs", durationElapsedHashing.Microseconds()),
		)
	}

	return nil
}

// gracefulShutdown closes library connection.
func (command *HashData) gracefulShutdown() error {
	command.logger.Info("Closing crypto broker library connection")
	return command.cryptoBrokerLibrary.Close()
}
