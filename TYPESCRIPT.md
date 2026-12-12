# TypeScript Guide

TypeScript-specific usage for `protoc-gen-nats-micro`.

## Setup

### Prerequisites

- A supported Node.js 22+ release or Bun for the Node transport
- Buf and the `protoc-gen-nats-micro` binary on your path
- A proto2 or proto3 input for the Node target. Its companion `@protobuf-ts/plugin` does not support the Edition 2026 schemas used by the repository examples.

### Installation

```bash
npm install @nats-io/nats-core@3.5 @nats-io/transport-node@3.5 @nats-io/services@3.5 @protobuf-ts/runtime @protobuf-ts/runtime-rpc
npm install --save-dev @protobuf-ts/plugin
```

### Code Generation

```yaml
# buf.gen.ts.yaml
version: v2
plugins:
  - local: protoc-gen-ts
    out: gen
    opt: [output_javascript, long_type_string]
  - local: protoc-gen-nats-micro
    out: gen
    opt: [language=typescript, paths=source_relative]
```

```bash
PATH="./node_modules/.bin:$PATH" buf generate --template buf.gen.ts.yaml .
```

## Generated Files

For each `.proto` file with services, two files are generated:

| File                | Contents                                                                   |
| ------------------- | -------------------------------------------------------------------------- |
| `*_nats.pb.ts`      | Service interface, client class, error types, registration function        |
| `shared_nats.pb.ts` | Shared interceptor types, header utilities, error codes (once per package) |

## Server Usage

```typescript
import { connect } from "@nats-io/transport-node";
import {
  type IProductServiceNats,
  registerProductServiceHandlers,
} from "./gen/product/v1/service_nats.pb";

class ProductServiceImpl implements IProductServiceNats {
  async createProduct(
    req: CreateProductRequest,
  ): Promise<CreateProductResponse> {
    // implementation
  }
}

const nc = await connect();
const impl = new ProductServiceImpl();
const service = await registerProductServiceHandlers(nc, impl, {
  serverInterceptors: [loggingInterceptor],
});
```

## Client Usage

```typescript
import { connect } from "@nats-io/transport-node";
import { ProductServiceNatsClient } from "./gen/product/v1/service_nats.pb";

const nc = await connect();
const client = new ProductServiceNatsClient(nc, {
  clientInterceptors: [clientLoggingInterceptor],
});

const response = await client.createProduct(request);
```

## Browser client

Generate `language=web-ts` alongside `protoc-gen-es` with `target=ts`, sending both outputs to a dedicated browser directory. Install `@bufbuild/protobuf` v2 and `@nats-io/nats-core` v3.5 for the client and enable a WebSocket listener on the NATS server.

```typescript
import { wsconnect } from "@nats-io/nats-core";
import { ProductServiceNatsClient } from "./web/product/v1/service_nats.pb";

const nc = await wsconnect({ servers: "wss://nats.example.com" });
const client = new ProductServiceNatsClient(nc);
```

## Key-value and object storage

For RPCs with persistence annotations, install the matching v3.5 storage modules. The generated `jetstream` option accepts bucket accessors. Registration supplies bucket options for creation, and individual operations open the named bucket.

```typescript
import { nanos } from "@nats-io/nats-core";
import { Kvm, type KvOptions } from "@nats-io/kv";
import { Objm, type ObjectStoreOptions } from "@nats-io/obj";

const kv = new Kvm(nc);
const objects = new Objm(nc);
const jetstream = {
  views: {
    kv: (name: string, options?: Partial<KvOptions>) =>
      options ? kv.create(name, options) : kv.open(name),
    os: (name: string, options?: Partial<ObjectStoreOptions>) =>
      options
        ? objects.create(name, { ...options, ttl: nanos(options.ttl ?? 0) })
        : objects.open(name),
  },
};

await registerProductServiceHandlers(nc, impl, { jetstream });
const client = new ProductServiceNatsClient(nc, { jetstream });
```

## Interceptors

### Server Interceptor

```typescript
import type { UnaryServerInterceptor } from "./gen/product/v1/shared_nats.pb";

const loggingInterceptor: UnaryServerInterceptor = async (
  request,
  info,
  handler,
) => {
  console.log(`[${info.service}] ${info.method} called`);
  const start = Date.now();
  const response = await handler(request);
  console.log(`[${info.service}] ${info.method} took ${Date.now() - start}ms`);
  return response;
};
```

### Client Interceptor

```typescript
import type { UnaryClientInterceptor } from "./gen/product/v1/shared_nats.pb";

const clientInterceptor: UnaryClientInterceptor = async (
  method,
  request,
  reply,
  invoker,
  headers,
) => {
  headers?.set("X-Request-Id", crypto.randomUUID());
  await invoker(method, request, reply, headers);
};
```

## Error Handling

```typescript
import {
  ProductServiceError,
  isProductServiceNotFound,
  newProductServiceNotFoundError,
} from "./gen/product/v1/service_nats.pb";

// Throw typed errors from server handlers
throw newProductServiceNotFoundError("GetProduct", "product not found");

// Check error types on the client
try {
  await client.getProduct(request);
} catch (err) {
  if (isProductServiceNotFound(err)) {
    // handle not found
  }
}
```

## See Also

- [API.md](API.md) — Proto extension options reference
- [PYTHON.md](PYTHON.md) — Python-specific guide
