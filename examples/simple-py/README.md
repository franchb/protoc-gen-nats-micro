# Simple Python NATS Micro Example

This example demonstrates using `protoc-gen-nats-micro` to generate Python code for NATS Micro services.

## Prerequisites

- Python 3.10 or higher
- NATS Server running on `localhost:4222`
- Go, Buf CLI and the protobuf compiler (`protoc` 36.2 or later) on your path

## Setup

From the repository root, run `task test:python` to generate and test the Python modules in the example's virtual environment. For a manual setup, activate a virtual environment and run the following commands from the repository root.

```bash
python -m pip install -r examples/simple-py/requirements.txt
go build -C tools/protoc-gen-nats-micro -o protoc-gen-nats-micro .
buf generate --template examples/buf-configs/buf.gen.py.yaml
python -m unittest discover -s examples/simple-py
```

This generates:
- `gen/example/v1/service_pb2.py` - Protobuf message definitions
- `gen/example/v1/service_nats_pb2.py` - NATS Micro server and client code
- `gen/example/v1/shared_nats_pb2.py` - Shared types (errors, interceptors, headers)

## Running

### Start the Server

```bash
task run:python:server
```

You should see:
```
Connected to NATS
ExampleService registered and running
Service ID: <generated id>
Service name: example_service
Service version: 1.0.0

Server is running. Press Ctrl+C to stop.
```

### Run the Client

In another terminal:

```bash
task run:python:client
```

You should see the client making requests and receiving responses:
```
Connected to NATS
ExampleService client created

=== Testing Echo ===
Response: Hello from Python!
Timestamp: 1234567890
Response headers: {}

=== Testing Echo with Headers ===
Response: Hello from Python!
Response headers: {}

=== Testing GetGreeting ===
Greeting: Hello, Python Developer!
Response headers: {}

...
```

## Features Demonstrated

### Basic Service Registration
```python
# Server
handler = MyExampleService()
service = await register_example_service(nc, handler)
```

### Type-Safe Handler Implementation
```python
class MyExampleService(ExampleServiceHandler):
    async def echo(
        self,
        req: pb.EchoRequest,
        info: ServerInfo
    ) -> pb.EchoResponse:
        print(f"Headers: {info.headers}")
        return pb.EchoResponse(
            message=req.message,
            timestamp=int(time.time())
        )
```

### Client with Headers
```python
# Client
client = ExampleServiceClient(nc)
resp, headers = await client.echo(
    req,
    headers={"X-User-ID": "12345"}
)
```

### Custom Timeouts
```python
resp, headers = await client.get_greeting(
    req,
    timeout=5.0  # 5 second timeout
)
```

### Service Discovery
```python
for endpoint in client.endpoints():
    print(endpoint)
# Output:
#   example-service.echo
#   example-service.get-greeting
```

## Next Steps

For more advanced examples with interceptors and error handling, see:
- `examples/complex-server/` - Go server with interceptors
- `examples/complex-client/` - Go client with interceptors
- `examples/simple-ts/` - TypeScript implementation

For API documentation, see [API.md](../../API.md) in the repository root.
