
### Main Options

| Name | ENV | Type | Default | Description |
|------|-----|------|---------|-------------|
| root                 | ROOT                 | string |  | Static files root directory |
| html                 | -                    | string | `html` | Static site subdirectory |
| priv                 | -                    | string | `/my/` | URI prefix for pages which requires auth |
| version              | -                    | bool | `false` | Show version and exit |
| config_gen           | CONFIG_GEN           | ,json,md,mk |  | Generate and print config definition in given format and exit (default: '', means skip) |
| config_dump          | CONFIG_DUMP          | string |  | Dump config dest filename |

### Logging Options {#log}

| Name | ENV | Type | Default | Description |
|------|-----|------|---------|-------------|
| log.debug            | LOG_DEBUG            | bool | `false` | Show debug info |
| log.format           | LOG_FORMAT           | ,text,json |  | Output format (default: '', means use text if DEBUG) |
| log.time_format      | LOG_TIME_FORMAT      | string | `2006-01-02 15:04:05.000` | Time format for text output |
| log.dest             | LOG_DEST             | string |  | Log destination (default: '', means STDERR) |

### Auth Service Options {#as}

| Name | ENV | Type | Default | Description |
|------|-----|------|---------|-------------|
| as.my_url            | -                    | string |  | Own host URL (autodetect if empty) |
| as.cb_url            | -                    | string | `/login` | URL for Auth server's redirect |
| as.do401             | AS_DO401             | bool | `false` | Do not redirect with http.StatusUnauthorized, process it |
| as.host              | AS_HOST              | string | `http://gitea:8080` | Authorization Server host |
| as.team              | AS_TEAM              | string | `dcape` | Authorization Server team which members has access to resource |
| as.client_id         | AS_CLIENT_ID         | string |  | Authorization Server Client ID |
| as.client_key        | AS_CLIENT_KEY        | string |  | Authorization Server Client key |
| as.cache_expire      | -                    | time.Duration | `5m` | Cache expire interval |
| as.cache_cleanup     | -                    | time.Duration | `10m` | Cache cleanup interval |
| as.client_timeout    | -                    | time.Duration | `10s` | HTTP Client timeout |
| as.auth_header       | -                    | string | `X-narra-token` | Use token from this header if given |
| as.cookie_domain     | -                    | string |  | Auth cookie domain |
| as.cookie_name       | -                    | string | `narra_token` | Auth cookie name |
| as.cookie_sign       | AS_COOKIE_SIGN_KEY   | string |  | Cookie sign key (32 or 64 bytes) |
| as.cookie_crypt      | AS_COOKIE_CRYPT_KEY  | string |  | Cookie crypt key (16, 24, or 32 bytes) |
| as.user_header       | AS_USER_HEADER       | string | `X-Username` | HTTP Response Header for username |
| as.basic_realm       | -                    | string | `narra` | Basic Auth realm |
| as.basic_username    | -                    | string | `token` | Basic Auth user name |
| as.basic_useragent   | -                    | string | `docker/` | UserAgent which requires Basic Auth |

### Endpoint Options {#as.ep}

| Name | ENV | Type | Default | Description |
|------|-----|------|---------|-------------|
| as.ep.auth           | -                    | string | `/login/oauth/authorize` | Auth URI |
| as.ep.token          | -                    | string | `/login/oauth/access_token` | Token URI |
| as.ep.user           | -                    | string | `/api/v1/user` | User info URI |
| as.ep.teams          | -                    | string | `/api/v1/user/orgs` | User teams URI |
| as.ep.team_name      | -                    | string | `username` | Teams response field name for team name |

### Storage Options {#db}

| Name | ENV | Type | Default | Description |
|------|-----|------|---------|-------------|
| db.meta_ttl          | -                    | time.Duration | `240h` | Metadata TTL |
| db.data_ttl          | -                    | time.Duration | `24h` | Data TTL |
| db.cleanup           | -                    | time.Duration | `10m` | Cleanup interval |

### Server Options {#srv}

| Name | ENV | Type | Default | Description |
|------|-----|------|---------|-------------|
| srv.grace            | SRV_GRACE            | time.Duration | `10s` | Shutdown timeout |

### HTTP Options {#http}

| Name | ENV | Type | Default | Description |
|------|-----|------|---------|-------------|
| http.listen          | HTTP_LISTEN          | string | `:8080` | Addr and port which server listens at |
| http.maxheader       | -                    | int |  | MaxHeaderBytes |
| http.rto             | -                    | time.Duration | `10s` | HTTP read timeout |
| http.wto             | -                    | time.Duration | `60s` | HTTP write timeout, '0' means disable |
| http.rhto            | -                    | time.Duration | `10s` | HTTP read header timeout |
| http.ito             | -                    | time.Duration | `10s` | HTTP idle timeout |
| http.ip_header       | HTTP_IP_HEADER       | string | `X-Real-IP` | HTTP Request Header for remote IP |
| http.user_header     | HTTP_USER_HEADER     | string | `X-Username` | HTTP Request Header for username |
| http.access_log      | HTTP_ACCESS_LOG      | string |  | HTTP access log filename (default: STDOUT, '-' means disable) |
| http.etag            | HTTP_ETAG            | bool | `false` | Add ETAG in HTTP response |
| http.etag_max_body_bytes | HTTP_ETAG_MAX_BODY_BYTES | int | `1048576` | Maximum response body size buffered for ETag; non-positive means 1 MiB |

### HTTPS Options {#http.tls}

| Name | ENV | Type | Default | Description |
|------|-----|------|---------|-------------|
| http.tls.cert        | HTTP_TLS_CERT        | string |  | CertFile for serving HTTPS instead HTTP |
| http.tls.key         | HTTP_TLS_KEY         | string |  | KeyFile for serving HTTPS instead HTTP |
| http.tls.no-check    | -                    | bool | `false` | disable tls certificate validation |

### Version response Options {#http.vr}

| Name | ENV | Type | Default | Description |
|------|-----|------|---------|-------------|
| http.vr.prefix       | -                    | string | `/js/version.js` | URL for version response |
| http.vr.format       | -                    | string | `document.addEventListener('DOMContentLoaded', () => { appVersion.innerText = '%s'; });\n` | Format string for version response |
| http.vr.ctype        | -                    | string | `text/javascript` | js code Content-Type header |

### gRPC Options {#grpc}

| Name | ENV | Type | Default | Description |
|------|-----|------|---------|-------------|
| grpc.listen          | GRPC_LISTEN          | string | `:9090` | Addr and port which gRPC server listens at |

### OpenTelemetry Options {#otel}

| Name | ENV | Type | Default | Description |
|------|-----|------|---------|-------------|
| otel.exporter_otlp_endpoint | OTEL_EXPORTER_OTLP_ENDPOINT | string | `http://localhost:4317` | OTLP gRPC endpoint URL |
| otel.service_instance_id | OTEL_SERVICE_INSTANCE_ID | string |  | Unique service instance id, e.g. pod name, pod UID, hostname, or container id |
| otel.metric_interval | OTEL_METRIC_INTERVAL | time.Duration | `10s` | OTLP metrics export interval |
| otel.shutdown_timeout | OTEL_SHUTDOWN_TIMEOUT | time.Duration | `5s` | OpenTelemetry shutdown timeout |
| otel.trace_sample_percent | OTEL_TRACE_SAMPLE_PERCENT | int | `100` | Percentage of new root traces to sample, from 0% to 100% |
| otel.enable_traces   | OTEL_ENABLE_TRACES   | bool | `false` | Enable traces export |
| otel.enable_metrics  | OTEL_ENABLE_METRICS  | bool | `false` | Enable metrics export |
| otel.enable_go_runtime_metrics | OTEL_ENABLE_GO_RUNTIME_METRICS | bool | `false` | Enable Go runtime metrics collection |
