expected_context = "docker-desktop"
current_context = k8s_context()
if current_context != expected_context:
    fail(
        "Tilt is restricted to Kubernetes context 'docker-desktop'; current context is %r."
        % current_context
    )

allow_k8s_contexts(expected_context)

docker_build(
    "rideshare/api-gateway:local",
    ".",
    dockerfile="services/api-gateway/Dockerfile",
    target="dev",
    live_update=[
        fall_back_on([
            "services/api-gateway/go.mod",
            "services/api-gateway/Dockerfile",
            "services/api-gateway/dev-entrypoint.sh",
        ]),
        sync("services/api-gateway/main.go", "/src/main.go"),
        sync("services/api-gateway/websocket.go", "/src/websocket.go"),
        sync("services/api-gateway/webhook.go", "/src/webhook.go"),
        sync("services/api-gateway/tracing.go", "/src/tracing.go"),
        sync("services/trip/gen", "/trip/gen"),
        sync("services/driver/gen", "/driver/gen"),
        run(
            "cd /src && go build -o /tmp/api-gateway.new . "
            + "&& mv /tmp/api-gateway.new /tmp/api-gateway "
            + "&& kill -TERM $(cat /tmp/api-gateway.pid)"
        ),
    ],
)

docker_build(
    "rideshare/web:local",
    "web",
    dockerfile="web/Dockerfile",
    live_update=[
        fall_back_on([
            "web/Dockerfile",
            "web/package.json",
            "web/package-lock.json",
        ]),
        sync("web/app", "/app/app"),
        sync("web/components", "/app/components"),
        sync("web/config", "/app/config"),
        sync("web/lib", "/app/lib"),
        sync("web/public", "/app/public"),
        sync("web/next.config.ts", "/app/next.config.ts"),
        sync("web/next-env.d.ts", "/app/next-env.d.ts"),
        sync("web/tsconfig.json", "/app/tsconfig.json"),
    ],
)

docker_build(
    "rideshare/trip:local",
    ".",
    dockerfile="services/trip/Dockerfile",
    target="dev",
    live_update=[
        fall_back_on([
            "services/trip/go.mod",
            "services/trip/go.sum",
            "services/trip/Dockerfile",
            "services/trip/dev-entrypoint.sh",
        ]),
        sync("services/trip/main.go", "/src/main.go"),
        sync("services/trip/store.go", "/src/store.go"),
        sync("services/trip/gen", "/src/gen"),
        run(
            "cd /src && go build -o /tmp/trip-service.new . "
            + "&& mv /tmp/trip-service.new /tmp/trip-service "
            + "&& kill -TERM $(cat /tmp/trip-service.pid)"
        ),
    ],
)

docker_build(
    "rideshare/driver:local",
    ".",
    dockerfile="services/driver/Dockerfile",
    target="dev",
    live_update=[
        fall_back_on([
            "services/driver/go.mod",
            "services/driver/go.sum",
            "services/driver/Dockerfile",
            "services/driver/dev-entrypoint.sh",
        ]),
        sync("services/driver/main.go", "/src/main.go"),
        sync("services/driver/gen", "/src/gen"),
        run(
            "cd /src && go build -o /tmp/driver-service.new . "
            + "&& mv /tmp/driver-service.new /tmp/driver-service "
            + "&& kill -TERM $(cat /tmp/driver-service.pid)"
        ),
    ],
)

docker_build(
    "rideshare/payment:local",
    ".",
    dockerfile="services/payment/Dockerfile",
    target="dev",
)

k8s_yaml([
    "infra/k8s/api-gateway.yaml",
    "infra/k8s/driver.yaml",
    "infra/k8s/jaeger.yaml",
    "infra/k8s/mongodb.yaml",
    "infra/k8s/payment.yaml",
    "infra/k8s/rabbitmq.yaml",
    "infra/k8s/stripe-cli.yaml",
    "infra/k8s/trip.yaml",
    "infra/k8s/web.yaml",
])

k8s_resource("api-gateway", port_forwards=8081)
k8s_resource("driver", port_forwards=50052)
k8s_resource("jaeger", port_forwards=16686)
k8s_resource("mongodb", port_forwards=27017)
k8s_resource("payment", port_forwards=8082)
k8s_resource("rabbitmq", port_forwards=[
    port_forward(5672, 5672, name="AMQP"),
    port_forward(15672, 15672, name="Management UI"),
])
k8s_resource("trip", port_forwards=50051)
k8s_resource("web", port_forwards=3000)
