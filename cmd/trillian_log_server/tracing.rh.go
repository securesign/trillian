//
// Copyright 2026 The Sigstore Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// This file carries a downstream-only (RHTAS) addition: OpenTelemetry tracing
// startup for the trillian_log_server command. It is deliberately kept in a
// dedicated file so the customization is easy to identify and causes minimal
// conflicts in files maintained upstream.

package main

import (
	"context"
	"flag"

	"github.com/securesign/sigstore-observability-instrumentation/tracing"
	"google.golang.org/grpc"
)

var tracingConfig = tracing.DefaultConfig()

func init() {
	tracingConfig.AddFlags(flag.CommandLine)
}

// setupTracing initializes OpenTelemetry tracing via the shared Sigstore
// observability library and returns the shutdown function together with a
// gRPC server option that traces incoming RPCs. When tracing is disabled,
// setup is a no-op and the returned server option records no spans.
func setupTracing(ctx context.Context) (func(context.Context) error, grpc.ServerOption, error) {
	shutdown, err := tracing.Setup(ctx, tracingConfig, tracing.WithServiceName("trillian-logserver"))
	if err != nil {
		return nil, nil, err
	}
	return shutdown, tracing.GRPCServerOption(), nil
}
