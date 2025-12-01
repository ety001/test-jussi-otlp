package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.opentelemetry.io/otel/trace"
)

// JSONRPCRequest represents a JSON-RPC 2.0 request
// Params can be either an object (map) or an array
type JSONRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"` // Can be map[string]interface{} or []interface{}
	ID      interface{} `json:"id"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 response
type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
	ID      interface{} `json:"id"`
}

// RPCError represents a JSON-RPC error
type RPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// HandleRequest routes JSON-RPC requests to appropriate handlers
func HandleRequest(ctx context.Context, req *JSONRPCRequest) *JSONRPCResponse {
	// Extract trace context from parent span (propagated from jussi)
	ctx, span := StartSpan(ctx, "test.handle_request",
		trace.WithSpanKind(trace.SpanKindServer),
	)
	defer span.End()

	// Add request attributes
	AddSpanAttribute(span, "jsonrpc.method", req.Method)
	AddSpanAttribute(span, "jsonrpc.id", fmt.Sprintf("%v", req.ID))

	if req.Params != nil {
		paramsJSON, _ := json.Marshal(req.Params)
		AddSpanAttribute(span, "jsonrpc.params", string(paramsJSON))
	}

	var result interface{}
	var err error

	// Route to appropriate handler based on method
	// Jussi forwards the original method name, so we receive "otlp_tester_api.echo"
	// We extract the last part after the last dot as the actual method name
	methodParts := strings.Split(req.Method, ".")
	actualMethod := methodParts[len(methodParts)-1]

	// Convert params to map if it's an object, or handle array format
	var paramsMap map[string]interface{}
	if req.Params != nil {
		if m, ok := req.Params.(map[string]interface{}); ok {
			paramsMap = m
		} else if arr, ok := req.Params.([]interface{}); ok && len(arr) > 0 {
			// Handle array format: convert first element if it's a map
			if m, ok := arr[0].(map[string]interface{}); ok {
				paramsMap = m
			}
		}
	}

	switch actualMethod {
	case "echo":
		result, err = handleEcho(ctx, paramsMap)
	case "slow":
		result, err = handleSlow(ctx, paramsMap)
	case "nested":
		result, err = handleNested(ctx, paramsMap)
	case "error":
		result, err = handleError(ctx, paramsMap)
	case "timeout":
		result, err = handleTimeout(ctx, paramsMap)
	default:
		err = fmt.Errorf("unknown method: %s", req.Method)
		RecordSpanError(span, err)
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			Error: &RPCError{
				Code:    -32601,
				Message: "Method not found",
				Data:    err.Error(),
			},
			ID: req.ID,
		}
	}

	if err != nil {
		RecordSpanError(span, err)
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			Error: &RPCError{
				Code:    -32603,
				Message: "Internal error",
				Data:    err.Error(),
			},
			ID: req.ID,
		}
	}

	SetSpanSuccess(span)
	return &JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  result,
		ID:      req.ID,
	}
}

// handleEcho demonstrates simple echo with multiple spans
func handleEcho(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	if params == nil {
		params = make(map[string]interface{})
	}
	ctx, span := StartSpan(ctx, "test.echo",
		trace.WithSpanKind(trace.SpanKindInternal),
	)
	defer span.End()

	// Span 1: Parse request
	_, parseSpan := StartSpan(ctx, "test.echo.parse_request")
	message := ""
	if msg, ok := params["message"].(string); ok {
		message = msg
	}
	AddSpanAttribute(parseSpan, "echo.message", message)
	parseSpan.End()

	// Span 2: Process data
	_, processSpan := StartSpan(ctx, "test.echo.process_data")
	time.Sleep(10 * time.Millisecond) // Simulate processing
	processedMessage := fmt.Sprintf("Echo: %s", message)
	AddSpanAttribute(processSpan, "echo.processed_length", fmt.Sprintf("%d", len(processedMessage)))
	processSpan.End()

	// Span 3: Format response
	_, formatSpan := StartSpan(ctx, "test.echo.format_response")
	response := map[string]interface{}{
		"message":   processedMessage,
		"timestamp": time.Now().Unix(),
	}
	formatSpan.End()

	SetSpanSuccess(span)
	return response, nil
}

// handleSlow demonstrates slow operation with timing spans
func handleSlow(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	if params == nil {
		params = make(map[string]interface{})
	}
	ctx, span := StartSpan(ctx, "test.slow",
		trace.WithSpanKind(trace.SpanKindInternal),
	)
	defer span.End()

	// Get duration parameter
	duration := 1.0 // default 1 second
	if d, ok := params["duration"].(float64); ok {
		duration = d
	}
	AddSpanAttribute(span, "slow.duration_seconds", fmt.Sprintf("%.2f", duration))

	// Span 1: Request received
	_, receivedSpan := StartSpan(ctx, "test.slow.request_received")
	AddSpanAttribute(receivedSpan, "slow.operation", "receive")
	receivedSpan.End()

	// Span 2: Sleep operation (this will show up as a long span in Jaeger)
	ctx, sleepSpan := StartSpan(ctx, "test.slow.sleep_operation")
	AddSpanAttribute(sleepSpan, "slow.sleep_duration", fmt.Sprintf("%.2fs", duration))
	sleepStart := time.Now()
	time.Sleep(time.Duration(duration * float64(time.Second)))
	sleepDuration := time.Since(sleepStart)
	AddSpanAttribute(sleepSpan, "slow.actual_duration", fmt.Sprintf("%.2fms", sleepDuration.Seconds()*1000))
	sleepSpan.End()

	// Span 3: Prepare response
	ctx, prepareSpan := StartSpan(ctx, "test.slow.prepare_response")
	time.Sleep(5 * time.Millisecond) // Small delay for response preparation
	response := map[string]interface{}{
		"status":    "completed",
		"duration":  duration,
		"timestamp": time.Now().Unix(),
	}
	prepareSpan.End()

	SetSpanSuccess(span)
	return response, nil
}

// handleNested demonstrates nested spans (parent-child relationships)
func handleNested(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	if params == nil {
		params = make(map[string]interface{})
	}
	ctx, span := StartSpan(ctx, "test.nested",
		trace.WithSpanKind(trace.SpanKindInternal),
	)
	defer span.End()

	AddSpanAttribute(span, "nested.level", "0")

	// Outer operation span
	ctx, outerSpan := StartSpan(ctx, "test.nested.outer_operation")
	AddSpanAttribute(outerSpan, "nested.level", "1")
	AddSpanAttribute(outerSpan, "nested.operation", "outer")

	time.Sleep(20 * time.Millisecond)

	// Inner operation span (child of outer)
	ctx, innerSpan := StartSpan(ctx, "test.nested.inner_operation")
	AddSpanAttribute(innerSpan, "nested.level", "2")
	AddSpanAttribute(innerSpan, "nested.operation", "inner")

	time.Sleep(15 * time.Millisecond)

	// Sub-operation span (child of inner)
	ctx, subSpan := StartSpan(ctx, "test-jussi-otlp.nested.sub_operation")
	AddSpanAttribute(subSpan, "nested.level", "3")
	AddSpanAttribute(subSpan, "nested.operation", "sub")

	time.Sleep(10 * time.Millisecond)

	// Simulate some work with another nested span
	ctx, workSpan := StartSpan(ctx, "test-jussi-otlp.nested.sub_operation.work")
	AddSpanAttribute(workSpan, "nested.level", "4")
	AddSpanAttribute(workSpan, "nested.operation", "work")
	time.Sleep(5 * time.Millisecond)
	workSpan.End()

	subSpan.End()
	innerSpan.End()
	outerSpan.End()

	response := map[string]interface{}{
		"status":    "nested_operation_completed",
		"levels":    4,
		"timestamp": time.Now().Unix(),
	}

	SetSpanSuccess(span)
	return response, nil
}

// handleError demonstrates error handling with different error types
func handleError(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	if params == nil {
		params = make(map[string]interface{})
	}
	ctx, span := StartSpan(ctx, "test.error",
		trace.WithSpanKind(trace.SpanKindInternal),
	)
	defer span.End()

	// Get error type from params
	errorType := "generic"
	if et, ok := params["error_type"].(string); ok {
		errorType = et
	}
	AddSpanAttribute(span, "error.type", errorType)

	// Span 1: Validate input
	_, validateSpan := StartSpan(ctx, "test.error.validate_input")
	AddSpanAttribute(validateSpan, "error.validation.stage", "input")

	// Check for required parameters
	if errorType == "" {
		validateSpan.End()
		err := fmt.Errorf("error_type parameter is required")
		RecordSpanError(span, err)
		return nil, err
	}
	validateSpan.End()

	// Span 2: Process based on error type
	_, processSpan := StartSpan(ctx, "test.error.process")
	AddSpanAttribute(processSpan, "error.processing.type", errorType)

	time.Sleep(50 * time.Millisecond) // Simulate some processing

	var err error
	switch errorType {
	case "validation":
		err = fmt.Errorf("validation error: invalid input parameters")
		AddSpanAttribute(processSpan, "error.code", "VALIDATION_ERROR")
	case "not_found":
		err = fmt.Errorf("resource not found: id=%v", params["resource_id"])
		AddSpanAttribute(processSpan, "error.code", "NOT_FOUND")
	case "permission":
		err = fmt.Errorf("permission denied: insufficient privileges")
		AddSpanAttribute(processSpan, "error.code", "PERMISSION_DENIED")
	case "database":
		err = fmt.Errorf("database connection failed: timeout after 5s")
		AddSpanAttribute(processSpan, "error.code", "DATABASE_ERROR")
	case "network":
		err = fmt.Errorf("network error: connection refused to upstream service")
		AddSpanAttribute(processSpan, "error.code", "NETWORK_ERROR")
	default:
		err = fmt.Errorf("generic error: something went wrong")
		AddSpanAttribute(processSpan, "error.code", "GENERIC_ERROR")
	}

	if err != nil {
		RecordSpanError(processSpan, err)
		AddSpanAttribute(processSpan, "error.message", err.Error())
	}
	processSpan.End()

	if err != nil {
		RecordSpanError(span, err)
		return nil, err
	}

	SetSpanSuccess(span)
	return map[string]interface{}{
		"status":     "error_simulated",
		"error_type": errorType,
		"timestamp":  time.Now().Unix(),
	}, nil
}

// handleTimeout demonstrates timeout scenarios
func handleTimeout(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	if params == nil {
		params = make(map[string]interface{})
	}
	ctx, span := StartSpan(ctx, "test.timeout",
		trace.WithSpanKind(trace.SpanKindInternal),
	)
	defer span.End()

	// Get timeout duration and timeout type
	duration := 5.0 // default 5 seconds
	if d, ok := params["duration"].(float64); ok {
		duration = d
	}

	timeoutType := "exceed"
	if tt, ok := params["timeout_type"].(string); ok {
		timeoutType = tt
	}

	AddSpanAttribute(span, "timeout.duration_seconds", fmt.Sprintf("%.2f", duration))
	AddSpanAttribute(span, "timeout.type", timeoutType)

	// Create a context with timeout if timeout_type is "context"
	var cancel context.CancelFunc
	if timeoutType == "context" {
		timeoutDuration := time.Duration(duration) * time.Second
		ctx, cancel = context.WithTimeout(ctx, timeoutDuration)
		defer cancel()
		AddSpanAttribute(span, "timeout.context_timeout", fmt.Sprintf("%.2fs", duration))
	}

	// Span 1: Initial processing
	_, initSpan := StartSpan(ctx, "test.timeout.initial_processing")
	time.Sleep(100 * time.Millisecond)
	AddSpanAttribute(initSpan, "timeout.stage", "initial")
	initSpan.End()

	// Span 2: Long running operation
	_, longOpSpan := StartSpan(ctx, "test.timeout.long_operation")
	AddSpanAttribute(longOpSpan, "timeout.operation", "long_running")

	// Simulate long operation that may timeout
	startTime := time.Now()
	timeoutDuration := time.Duration(duration) * time.Second

	// Check context timeout if applicable
	done := make(chan bool, 1)
	go func() {
		time.Sleep(timeoutDuration + 1*time.Second) // Sleep longer than timeout
		done <- true
	}()

	select {
	case <-ctx.Done():
		// Context timeout occurred
		elapsed := time.Since(startTime)
		AddSpanAttribute(longOpSpan, "timeout.elapsed_seconds", fmt.Sprintf("%.2f", elapsed.Seconds()))
		AddSpanAttribute(longOpSpan, "timeout.context_cancelled", "true")
		longOpSpan.End()

		err := fmt.Errorf("operation timeout: exceeded %v", timeoutDuration)
		RecordSpanError(span, err)
		RecordSpanError(longOpSpan, err)
		return nil, err
	case <-done:
		// Operation completed (shouldn't happen if timeout is set correctly)
		elapsed := time.Since(startTime)
		AddSpanAttribute(longOpSpan, "timeout.elapsed_seconds", fmt.Sprintf("%.2f", elapsed.Seconds()))
		longOpSpan.End()
	}

	// Span 3: Final processing (only if no timeout)
	if timeoutType != "context" || ctx.Err() == nil {
		_, finalSpan := StartSpan(ctx, "test.timeout.final_processing")
		time.Sleep(50 * time.Millisecond)
		finalSpan.End()
	}

	// If timeout_type is "exceed", simulate exceeding expected duration
	if timeoutType == "exceed" {
		AddSpanAttribute(span, "timeout.exceeded", "true")
		err := fmt.Errorf("operation exceeded expected duration: %v", timeoutDuration)
		RecordSpanError(span, err)
		return nil, err
	}

	SetSpanSuccess(span)
	return map[string]interface{}{
		"status":       "timeout_simulated",
		"timeout_type": timeoutType,
		"duration":     duration,
		"timestamp":    time.Now().Unix(),
	}, nil
}
