# Test Jussi OpenTelemetry Service

A simple Go JSON-RPC test service that integrates with OpenTelemetry/Jaeger to demonstrate distributed tracing. This service is designed to help understand how OpenTelemetry works and visualize trace data in Jaeger UI.

## Purpose

This service serves as a learning tool for understanding:
- How OpenTelemetry traces work
- How trace context propagates across services (jussi → test service)
- How spans are created and nested
- How to view distributed traces in Jaeger UI

## Architecture

```
Client Request
    ↓
Jussi (creates root span)
    ↓
Test Service (receives trace context, creates child spans)
    ↓
Jaeger (collects and visualizes traces)
```

## Available JSON-RPC Methods

### 1. `otlp_tester_api.echo`

Simple echo service that demonstrates multiple sequential spans.

**Request:**
```json
{
  "jsonrpc": "2.0",
  "method": "otlp_tester_api.echo",
  "params": {
    "message": "hello world"
  },
  "id": 1
}
```

**Response:**
```json
{
  "jsonrpc": "2.0",
  "result": {
    "message": "Echo: hello world",
    "timestamp": 1234567890
  },
  "id": 1
}
```

**Spans Created:**
- `test-jussi-otlp.handle_request` - Root span for request handling
- `test-jussi-otlp.echo` - Main echo operation span
- `test-jussi-otlp.echo.parse_request` - Request parsing span
- `test-jussi-otlp.echo.process_data` - Data processing span
- `test-jussi-otlp.echo.format_response` - Response formatting span

### 2. `otlp_tester_api.slow`

Simulates a slow operation with configurable sleep duration to demonstrate timing in spans.

**Request:**
```json
{
  "jsonrpc": "2.0",
  "method": "otlp_tester_api.slow",
  "params": {
    "duration": 2
  },
  "id": 2
}
```

**Response:**
```json
{
  "jsonrpc": "2.0",
  "result": {
    "status": "completed",
    "duration": 2,
    "timestamp": 1234567890
  },
  "id": 2
}
```

**Spans Created:**
- `test-jussi-otlp.handle_request` - Root span
- `test-jussi-otlp.slow` - Main slow operation span
- `test-jussi-otlp.slow.request_received` - Request received span
- `test-jussi-otlp.slow.sleep_operation` - Sleep operation span (shows long duration)
- `test-jussi-otlp.slow.prepare_response` - Response preparation span

### 3. `otlp_tester_api.nested`

Demonstrates deeply nested spans (parent-child relationships) to show span hierarchy.

**Request:**
```json
{
  "jsonrpc": "2.0",
  "method": "otlp_tester_api.nested",
  "params": {},
  "id": 3
}
```

**Response:**
```json
{
  "jsonrpc": "2.0",
  "result": {
    "status": "nested_operation_completed",
    "levels": 4,
    "timestamp": 1234567890
  },
  "id": 3
}
```

**Spans Created (Nested Hierarchy):**
- `test-jussi-otlp.handle_request` - Root span
- `test-jussi-otlp.nested` - Level 0
  - `test-jussi-otlp.nested.outer_operation` - Level 1
    - `test-jussi-otlp.nested.inner_operation` - Level 2
      - `test-jussi-otlp.nested.sub_operation` - Level 3
        - `test-jussi-otlp.nested.sub_operation.work` - Level 4

### 4. `otlp_tester_api.error`

Demonstrates error handling scenarios with different error types. Useful for testing error tracking in Jaeger UI.

**Request:**
```json
{
  "jsonrpc": "2.0",
  "method": "otlp_tester_api.error",
  "params": {
    "error_type": "validation"
  },
  "id": 4
}
```

**Available Error Types:**
- `validation` - Validation error
- `not_found` - Resource not found error
- `permission` - Permission denied error
- `database` - Database connection error
- `network` - Network connection error
- `generic` - Generic error (default)

**Response (Error):**
```json
{
  "jsonrpc": "2.0",
  "error": {
    "code": -32603,
    "message": "Internal error",
    "data": "validation error: invalid input parameters"
  },
  "id": 4
}
```

**Spans Created:**
- `test-jussi-otlp.handle_request` - Root span (marked as error)
- `test-jussi-otlp.error` - Main error span (marked as error)
  - `test-jussi-otlp.error.validate_input` - Input validation span
  - `test-jussi-otlp.error.process` - Error processing span (contains error details)

**In Jaeger UI:**
- Error spans are marked in red
- Error attributes include: `error.type`, `error.code`, `error.message`
- Useful for debugging error scenarios and understanding error propagation

### 5. `otlp_tester_api.timeout`

Demonstrates timeout scenarios to test timeout handling and visualization in Jaeger UI.

**Request (Context Timeout):**
```json
{
  "jsonrpc": "2.0",
  "method": "otlp_tester_api.timeout",
  "params": {
    "duration": 2,
    "timeout_type": "context"
  },
  "id": 5
}
```

**Request (Exceed Duration):**
```json
{
  "jsonrpc": "2.0",
  "method": "otlp_tester_api.timeout",
  "params": {
    "duration": 3,
    "timeout_type": "exceed"
  },
  "id": 6
}
```

**Timeout Types:**
- `context` - Uses Go context timeout (will timeout after specified duration)
- `exceed` - Simulates exceeding expected duration

**Response (Timeout Error):**
```json
{
  "jsonrpc": "2.0",
  "error": {
    "code": -32603,
    "message": "Internal error",
    "data": "operation timeout: exceeded 2s"
  },
  "id": 5
}
```

**Spans Created:**
- `test-jussi-otlp.handle_request` - Root span (marked as error on timeout)
- `test-jussi-otlp.timeout` - Main timeout span (marked as error)
  - `test-jussi-otlp.timeout.initial_processing` - Initial processing span
  - `test-jussi-otlp.timeout.long_operation` - Long operation span (shows timeout)
  - `test-jussi-otlp.timeout.final_processing` - Final processing span (only if no timeout)

**In Jaeger UI:**
- Timeout spans show long duration
- Timeout attributes include: `timeout.type`, `timeout.duration_seconds`, `timeout.elapsed_seconds`
- Useful for identifying performance issues and timeout scenarios

## Testing

### Using curl

Make sure jussi is running and accessible. Replace `localhost:8081` with your jussi endpoint if different.

#### Echo Test
```bash
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"otlp_tester_api.echo","params":{"message":"hello"},"id":1}'
```

#### Slow Operation Test
```bash
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"otlp_tester_api.slow","params":{"duration":2},"id":2}'
```

#### Nested Spans Test
```bash
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"otlp_tester_api.nested","params":{},"id":3}'
```

#### Error Test (Validation Error)
```bash
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"otlp_tester_api.error","params":{"error_type":"validation"},"id":4}'
```

#### Error Test (Database Error)
```bash
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"otlp_tester_api.error","params":{"error_type":"database"},"id":5}'
```

#### Timeout Test (Context Timeout)
```bash
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"otlp_tester_api.timeout","params":{"duration":2,"timeout_type":"context"},"id":6}'
```

#### Timeout Test (Exceed Duration)
```bash
curl -X POST http://localhost:8081/ \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"otlp_tester_api.timeout","params":{"duration":3,"timeout_type":"exceed"},"id":7}'
```

### Direct Service Access

You can also test the service directly (bypassing jussi):

```bash
curl -X POST http://localhost:8083/ \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"otlp_tester_api.echo","params":{"message":"hello"},"id":1}'
```

Note: When accessing directly, use `otlp_tester_api.*` methods.

## Viewing Traces in Jaeger UI

1. **Access Jaeger UI**: Navigate to `http://localhost:16686` (or your Jaeger endpoint)

2. **Search for Traces**:
   - Service: Select `test-jussi-otlp` or `jussi-go`
   - Operation: Select any operation name
   - Click "Find Traces"

3. **What to Look For**:
   - **Complete Trace**: You should see a trace that starts with jussi and continues to test-jussi-otlp
   - **Span Hierarchy**: Click on a trace to see the span tree
   - **Timing Information**: Each span shows duration
   - **Span Attributes**: Click on spans to see attributes (method, params, etc.)
   - **Trace Context**: Notice how the trace ID flows from jussi to test service

4. **Understanding Spans**:
   - **Root Span**: The top-level span (usually from jussi)
   - **Child Spans**: Nested operations within a service
   - **Span Duration**: Time taken for each operation
   - **Span Attributes**: Metadata about the operation (method name, parameters, etc.)
   - **Error Spans**: Spans with errors are marked in red and include error details
   - **Timeout Spans**: Long-running spans that may indicate timeout issues

5. **Filtering Traces**:
   - **By Service**: Select `test-jussi-otlp` or `jussi-go`
   - **By Operation**: Filter by operation name (e.g., `test.error`, `test.timeout`)
   - **By Tags**: Use tags like `error=true` to find error traces
   - **By Duration**: Filter traces by minimum/maximum duration

## Key Concepts Demonstrated

### 1. Trace Propagation
- Jussi creates a root span and propagates trace context via HTTP headers
- Test service extracts trace context and creates child spans
- All spans share the same trace ID, allowing Jaeger to visualize the complete request flow

### 2. Span Types
- **Server Span**: Created when receiving a request (`SpanKindServer`)
- **Internal Span**: Created for internal operations (`SpanKindInternal`)
- **Client Span**: Would be created for outgoing requests (not shown in this service)

### 3. Span Attributes
Each span includes attributes that provide context:
- Method name
- Request parameters
- Operation type
- Timing information
- Error information (if any)

### 4. Span Hierarchy
- Parent-child relationships show operation nesting
- Helps identify which operations are called within others
- Useful for understanding performance bottlenecks

## Configuration

The service is configured via environment variables:

- `PORT`: Server port (default: `8083`)
- `OTEL_SERVICE_NAME`: Service name for OpenTelemetry (default: `test-jussi-otlp`)
- `OTEL_EXPORTER_OTLP_ENDPOINT`: Jaeger OTLP endpoint (default: `http://jaeger:4318`)

## Deployment

The service is deployed via docker-compose in the jussi-next directory. It automatically:
- Builds from the source code
- Connects to the jussi-internal network
- Sends traces to Jaeger
- Receives requests from jussi

## Troubleshooting

### No traces appearing in Jaeger
1. Check that Jaeger is running: `docker ps | grep jaeger`
2. Verify OTLP endpoint: Check `OTEL_EXPORTER_OTLP_ENDPOINT` environment variable
3. Check service logs: `docker logs test-jussi-otlp`

### Service not receiving requests
1. Verify jussi configuration: Check `DEV_config.json` has the upstream entry
2. Check network connectivity: Ensure both services are on `jussi-internal` network
3. Verify service is running: `docker ps | grep test-jussi-otlp`

### Method not found errors
- Ensure you're using the correct method name format
- Method format: `otlp_tester_api.<method_name>` (e.g., `otlp_tester_api.echo`)
- This follows the same pattern as `condenser_api.get_accounts`

## Development

### Building Locally
```bash
cd /home/ety001/workspace/test-jussi-otlp
go mod download
go build -o test-jussi-otlp .
```

### Running Locally
```bash
export OTEL_SERVICE_NAME=test-jussi-otlp
export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
./test-jussi-otlp
```

### Testing Locally
```bash
curl -X POST http://localhost:8083/ \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"otlp_tester_api.echo","params":{"message":"test"},"id":1}'
```

## License

This is a test/learning service for understanding OpenTelemetry integration with Jussi.

