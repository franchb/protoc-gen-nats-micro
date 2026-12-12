# TypeScript

`protoc-gen-nats-micro` generates TypeScript code for the modular NATS.js v3 SDK. Node clients connect through `@nats-io/transport-node`. Browser clients use `wsconnect` from `@nats-io/nats-core`.

## Code Generation

```yaml
# buf.gen.ts.yaml
version: v2
plugins:
  - local: protoc-gen-ts
    out: gen
    opt: [output_javascript, long_type_string]
  - local: protoc-gen-nats-micro
    out: gen
    opt:
      - language=typescript
      - paths=source_relative
```

```bash
buf generate --template buf.gen.ts.yaml
```

## Generated Service Interface

```typescript
export interface IProductServiceNats {
  createProduct(
    req: CreateProductRequest,
  ): Promise<CreateProductResponse>;
  getProduct(
    req: GetProductRequest,
  ): Promise<GetProductResponse>;
}
```

## Server Registration

```typescript
import { connect } from "@nats-io/transport-node";

const nc = await connect();
await registerProductServiceHandlers(nc, {
  async createProduct(req) {
    return { product: { id: "123", name: req.name } };
  },
  async getProduct(req) {
    return { product: { id: req.id, name: "Widget" } };
  },
});
```

## Client Usage

```typescript
const client = new ProductServiceNatsClient(nc);
const response = await client.createProduct({ name: "Widget", price: 9.99 });
console.log(response.product.id);
```

## Streaming (Server-Streaming)

TypeScript supports server-streaming via `ClientStreamReceiver`:

```typescript
// Service handler
async function countUp(
  req: CountUpRequest,
  sender: ServerStreamSender<CountUpResponse>,
): Promise<void> {
  for (let i = 0; i < req.count; i++) {
    await sender.send({ number: req.start + i });
  }
}

// Client
const receiver = await client.countUp({ start: 1, count: 5 });
for await (const msg of receiver) {
  console.log(msg.number);
}
```

## Options

```typescript
// Custom subject prefix
const client = new ProductServiceNatsClient(nc, {
  subjectPrefix: "staging.api.v1",
});

// Interceptors
const client = new ProductServiceNatsClient(nc, {
  clientInterceptors: [loggingInterceptor],
});
```

::: info
See [TYPESCRIPT.md](https://github.com/franchb/protoc-gen-nats-micro/blob/main/TYPESCRIPT.md) in the repo for the full TypeScript reference.
:::
