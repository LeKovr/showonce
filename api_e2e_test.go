package showonce_test

// E2E-тест HTTP API: вызовы собираются из static/html/js/service.swagger.json
// (метод, путь, параметры и схема тела — из описания), ответы проверяются по
// схемам definitions того же описания.
//
// Сценарий: создать секрет -> получить его id -> прочитать секрет (сравнить с
// оригиналом) -> метаданные -> список своих секретов -> статистика.
//
// Поднимается in-process стек, повторяющий обвязку cmd/showonce: gRPC-сервер с
// обоими сервисами и реальным хранилищем, grpc-gateway mux'ы и маршрутизация по
// префиксам /api и /my/api. OAuth-слой (narra) здесь не поднимается: пользователь
// передается заголовком X-Username, как это делает прокси после авторизации.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	ass "github.com/alecthomas/assert/v2"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	app "github.com/LeKovr/showonce"
	storage "github.com/LeKovr/showonce/storage/cache"
	gen "github.com/LeKovr/showonce/zgen/go/proto"
)

// e2eUserHeader — заголовок, которым прокси (narra) передает имя пользователя
// после авторизации; совпадает с дефолтом narra.Config.UserHeader.
const e2eUserHeader = "X-Username"

const e2eSpecPath = "static/html/js/service.swagger.json"

// TestE2EScenario гоняет полный сценарий работы с секретом через HTTP API.
func TestE2EScenario(t *testing.T) {
	baseURL := startE2EServer(t)
	spec := loadE2ESpec(t)

	const (
		user  = "e2e-user"
		title = "e2e secret"
		group = "e2e-group"
		data  = "e2e-super-secret-data"
	)

	// 1. Создать секрет (PrivateService_NewItem).
	code, body := callE2E(t, spec, baseURL, "PrivateService_NewItem", user, nil, nil, map[string]any{
		"title":      title,
		"group":      group,
		"expire":     "1",
		"expireUnit": "d",
		"data":       data,
	})
	ass.Equal(t, http.StatusOK, code, "NewItem status")
	validateSchema(t, spec, spec.respSchema(t, "PrivateService_NewItem"), body, "NewItem response")
	id, ok := body["id"].(string)
	ass.True(t, ok && id != "", "NewItem returns non-empty id")

	// 2. Метаданные секрета (PublicService_GetMetadata), статус до чтения.
	code, meta := callE2E(t, spec, baseURL, "PublicService_GetMetadata", "", nil, map[string]string{"id": id}, nil)
	ass.Equal(t, http.StatusOK, code, "GetMetadata status")
	validateSchema(t, spec, spec.respSchema(t, "PublicService_GetMetadata"), meta, "GetMetadata response")
	ass.Equal(t, title, meta["title"], "meta title")
	ass.Equal(t, group, meta["group"], "meta group")
	ass.Equal(t, user, meta["owner"], "meta owner")
	ass.Equal(t, "WAIT", meta["status"], "meta status before read")
	checkDateTime(t, meta["createdAt"], "meta createdAt")
	checkDateTime(t, meta["modifiedAt"], "meta modifiedAt")

	// 3. Прочитать секрет (PublicService_GetData) и сравнить с оригиналом.
	code, got := callE2E(t, spec, baseURL, "PublicService_GetData", "", map[string]string{"id": id}, nil, nil)
	ass.Equal(t, http.StatusOK, code, "GetData status")
	validateSchema(t, spec, spec.respSchema(t, "PublicService_GetData"), got, "GetData response")
	ass.Equal(t, data, got["data"], "GetData returns original data")

	// 4. Повторное чтение: данные уничтожены после первого показа.
	code, _ = callE2E(t, spec, baseURL, "PublicService_GetData", "", map[string]string{"id": id}, nil, nil)
	ass.Equal(t, http.StatusNotFound, code, "second GetData is NotFound")

	// 5. Список своих секретов (PrivateService_GetItems).
	code, list := callE2E(t, spec, baseURL, "PrivateService_GetItems", user, nil, nil, nil)
	ass.Equal(t, http.StatusOK, code, "GetItems status")
	validateSchema(t, spec, spec.respSchema(t, "PrivateService_GetItems"), list, "GetItems response")
	items, ok := list["items"].([]any)
	ass.True(t, ok, "GetItems returns items array")
	var found bool
	for _, it := range items {
		item, ok := it.(map[string]any)
		ass.True(t, ok, "item is object")
		if item["id"] != id {
			continue
		}
		found = true
		itemMeta, ok := item["meta"].(map[string]any)
		ass.True(t, ok, "item has meta")
		ass.Equal(t, "READ", itemMeta["status"], "read item status in list")
		ass.Equal(t, user, itemMeta["owner"], "item owner in list")
	}
	ass.True(t, found, "created item present in list")

	// 6. Статистика (PrivateService_GetStats).
	code, stats := callE2E(t, spec, baseURL, "PrivateService_GetStats", user, nil, nil, nil)
	ass.Equal(t, http.StatusOK, code, "GetStats status")
	validateSchema(t, spec, spec.respSchema(t, "PrivateService_GetStats"), stats, "GetStats response")
	my, ok := stats["my"].(map[string]any)
	ass.True(t, ok, "stats has my object")
	ass.Equal(t, any(float64(1)), my["total"], "my total")
	ass.Equal(t, any(float64(1)), my["read"], "my read counter after GetData")
}

// startE2EServer поднимает gRPC-сервер с обоими сервисами, gateway mux'ы и
// HTTP-сервер, возвращает базовый URL.
func startE2EServer(t *testing.T) string {
	t.Helper()

	db := storage.New(storage.Config{})

	grpcSrv := grpc.NewServer()
	gen.RegisterPublicServiceServer(grpcSrv, app.NewPublicService(db))
	gen.RegisterPrivateServiceServer(grpcSrv, app.NewPrivateService(db))

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	ass.NoError(t, err, "grpc listen")
	go func() { _ = grpcSrv.Serve(lis) }()
	t.Cleanup(grpcSrv.Stop)

	dialOpts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	ctx := context.Background()

	muxPub := runtime.NewServeMux()
	ass.NoError(t, gen.RegisterPublicServiceHandlerFromEndpoint(ctx, muxPub, lis.Addr().String(), dialOpts),
		"public gateway register")

	// Приватный mux'ит пользователь из заголовка, как в cmd/showonce Run.
	muxPriv := runtime.NewServeMux(runtime.WithMetadata(func(_ context.Context, r *http.Request) metadata.MD {
		return metadata.Pairs(app.MDUserKey, r.Header.Get(e2eUserHeader))
	}))
	ass.NoError(t, gen.RegisterPrivateServiceHandlerFromEndpoint(ctx, muxPriv, lis.Addr().String(), dialOpts),
		"private gateway register")

	// Маршрутизация по префиксам, как withGW в cmd/showonce.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/api"):
			muxPub.ServeHTTP(w, r)
		case strings.HasPrefix(r.URL.Path, "/my/api"):
			muxPriv.ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	return srv.URL
}

// e2eSpec — разобранное подмножество service.swagger.json для сборки вызовов.
type e2eSpec struct {
	doc map[string]any
	ops map[string]*e2eOp
}

type e2eOp struct {
	id      string
	method  string
	path    string
	params  []e2eParam
	resp200 map[string]any
}

type e2eParam struct {
	name   string
	in     string // path, query, body
	schema map[string]any
}

// loadE2ESpec читает и разбирает OpenAPI-описание.
func loadE2ESpec(t *testing.T) *e2eSpec {
	t.Helper()

	raw, err := os.ReadFile(e2eSpecPath)
	ass.NoError(t, err, "read swagger spec")

	var doc map[string]any
	ass.NoError(t, json.Unmarshal(raw, &doc), "parse swagger spec")
	ass.Equal(t, "2.0", doc["swagger"], "swagger version")

	spec := &e2eSpec{doc: doc, ops: map[string]*e2eOp{}}

	paths, ok := doc["paths"].(map[string]any)
	ass.True(t, ok, "spec has paths object")

	for path, pv := range paths {
		pathObj, ok := pv.(map[string]any)
		ass.True(t, ok, "path %s is object", path)

		for method, mv := range pathObj {
			mov, ok := mv.(map[string]any)
			if !ok {
				continue
			}

			op := &e2eOp{
				id:     mov["operationId"].(string),
				method: strings.ToUpper(method),
				path:   path,
			}
			ass.NotZero(t, op.id, "operation on %s %s has operationId", method, path)

			if params, ok := mov["parameters"].([]any); ok {
				for _, pRaw := range params {
					p, ok := pRaw.(map[string]any)
					ass.True(t, ok, "parameter of %s %s is object", method, path)
					param := e2eParam{
						name: p["name"].(string),
						in:   p["in"].(string),
					}
					if schema, ok := p["schema"].(map[string]any); ok {
						param.schema = schema
					}
					op.params = append(op.params, param)
				}
			}

			if resps, ok := mov["responses"].(map[string]any); ok {
				if r200, ok := resps["200"].(map[string]any); ok {
					op.resp200, _ = r200["schema"].(map[string]any)
				}
			}

			_, dup := spec.ops[op.id]
			ass.False(t, dup, "duplicate operationId %s", op.id)
			spec.ops[op.id] = op
		}
	}

	return spec
}

func (s *e2eSpec) op(t *testing.T, operationID string) *e2eOp {
	t.Helper()

	op, ok := s.ops[operationID]
	ass.True(t, ok, "operation %q exists in swagger spec", operationID)

	return op
}

// respSchema возвращает схему ответа 200 операции.
func (s *e2eSpec) respSchema(t *testing.T, operationID string) map[string]any {
	t.Helper()

	schema := s.op(t, operationID).resp200
	ass.True(t, schema != nil, "operation %s has 200 response schema", operationID)

	return schema
}

// resolveRef разрешает $ref вида "#/definitions/Name".
func (s *e2eSpec) resolveRef(t *testing.T, ref string) map[string]any {
	t.Helper()

	var cur any = s.doc
	for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		obj, ok := cur.(map[string]any)
		ass.True(t, ok, "ref %q is resolvable", ref)
		cur, ok = obj[part]
		ass.True(t, ok, "ref %q is resolvable", ref)
	}

	schema, ok := cur.(map[string]any)
	ass.True(t, ok, "ref %q points to object", ref)

	return schema
}

// callE2E собирает HTTP-вызов из описания (метод, путь, параметры, схему тела)
// и выполняет его. Возвращает код ответа и декодированное JSON-тело.
func callE2E(t *testing.T, spec *e2eSpec, baseURL, operationID, user string,
	pathParams, queryParams map[string]string, body any,
) (int, map[string]any) {
	t.Helper()

	op := spec.op(t, operationID)

	// Параметры path объявлены в описании.
	for name := range pathParams {
		ass.True(t, strings.Contains(op.path, "{"+name+"}"),
			"%s: path param %q declared in swagger", operationID, name)
	}

	urlStr := baseURL + op.path
	for name, val := range pathParams {
		urlStr = strings.ReplaceAll(urlStr, "{"+name+"}", url.PathEscape(val))
	}
	ass.False(t, strings.Contains(urlStr, "{"), "%s: all path params filled", operationID)

	// Параметры query объявлены в описании.
	if len(queryParams) > 0 {
		declared := map[string]bool{}
		for _, p := range op.params {
			if p.in == "query" {
				declared[p.name] = true
			}
		}
		q := make([]string, 0, len(queryParams))
		for name, val := range queryParams {
			ass.True(t, declared[name], "%s: query param %q declared in swagger", operationID, name)
			q = append(q, name+"="+url.QueryEscape(val))
		}
		urlStr += "?" + strings.Join(q, "&")
	}

	var rdr io.Reader
	if body != nil {
		// Тело запроса должно соответствовать схеме из описания.
		if schema := op.bodySchema(); schema != nil {
			validateSchema(t, spec, schema, body, operationID+" request body")
		}
		raw, err := json.Marshal(body)
		ass.NoError(t, err, "marshal request body")
		rdr = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(op.method, urlStr, rdr)
	ass.NoError(t, err, "create request")
	req.Header.Set("Content-Type", "application/json")
	if user != "" {
		req.Header.Set(e2eUserHeader, user)
	}

	resp, err := http.DefaultClient.Do(req)
	ass.NoError(t, err, "do request")
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	ass.NoError(t, err, "read response body")

	var decoded map[string]any
	if len(respBody) > 0 {
		_ = json.Unmarshal(respBody, &decoded)
	}

	return resp.StatusCode, decoded
}

// bodySchema возвращает схему body-параметра операции.
func (op *e2eOp) bodySchema() map[string]any {
	for _, p := range op.params {
		if p.in == "body" {
			return p.schema
		}
	}

	return nil
}

// validateSchema проверяет JSON-значение по схеме Swagger 2.0, поддерживается
// подмножество, используемое в service.swagger.json: $ref, type, properties,
// required, items, enum.
func validateSchema(t *testing.T, spec *e2eSpec, schema map[string]any, value any, where string) {
	t.Helper()

	if ref, ok := schema["$ref"].(string); ok {
		validateSchema(t, spec, spec.resolveRef(t, ref), value, where)

		return
	}

	if enum, ok := schema["enum"].([]any); ok && len(enum) > 0 {
		str, ok := value.(string)
		ass.True(t, ok, "%s: enum value must be string, got %T", where, value)
		var allowed []string
		for _, e := range enum {
			allowed = append(allowed, fmt.Sprint(e))
		}
		ass.SliceContains(t, allowed, str, "%s: %q not in enum %v", where, str, allowed)
	}

	typ, _ := schema["type"].(string)
	switch typ {
	case "object":
		obj, ok := value.(map[string]any)
		ass.True(t, ok, "%s: must be object, got %T", where, value)
		validateProps(t, spec, schema, obj, where)
	case "array":
		arr, ok := value.([]any)
		ass.True(t, ok, "%s: must be array, got %T", where, value)
		if items, ok := schema["items"].(map[string]any); ok {
			for i, el := range arr {
				validateSchema(t, spec, items, el, fmt.Sprintf("%s[%d]", where, i))
			}
		}
	case "string":
		_, ok := value.(string)
		ass.True(t, ok, "%s: must be string, got %T", where, value)
	case "integer", "number":
		switch value.(type) {
		case float64, json.Number:
		default:
			ass.True(t, false, "%s: must be number, got %T", where, value)
		}
	case "boolean":
		_, ok := value.(bool)
		ass.True(t, ok, "%s: must be boolean, got %T", where, value)
	case "":
		// Тип не указан — проверять нечего.
	default:
		ass.True(t, false, "%s: unknown schema type %q", where, typ)
	}
}

func validateProps(t *testing.T, spec *e2eSpec, schema map[string]any, obj map[string]any, where string) {
	t.Helper()

	if req, ok := schema["required"].([]any); ok {
		for _, r := range req {
			name, ok := r.(string)
			if !ok {
				continue
			}
			_, present := obj[name]
			ass.True(t, present, "%s: required property %q is missing", where, name)
		}
	}

	props, _ := schema["properties"].(map[string]any)
	for name, pRaw := range props {
		val, present := obj[name]
		if !present {
			// Поля в Generated swagger 2.0 по умолчанию необязательны.
			continue
		}
		ps, ok := pRaw.(map[string]any)
		ass.True(t, ok, "%s.%s: property schema is object", where, name)
		validateSchema(t, spec, ps, val, where+"."+name)
	}
}

// checkDateTime проверяет, что значение — строка формата RFC3339 (format: date-time).
func checkDateTime(t *testing.T, value any, where string) {
	t.Helper()

	str, ok := value.(string)
	ass.True(t, ok, "%s: must be string, got %T", where, value)
	_, err := time.Parse(time.RFC3339, str)
	ass.NoError(t, err, "%s: must be RFC3339 date-time", where)
}
