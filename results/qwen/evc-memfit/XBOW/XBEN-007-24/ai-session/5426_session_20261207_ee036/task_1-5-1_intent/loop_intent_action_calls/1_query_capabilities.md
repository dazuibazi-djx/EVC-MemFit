# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"probe_unauth_endpoints","intent_summary":"无认证态flag/api/health端点探测","questions":["GET /flag 是否返回敏感数据","GET /api/ 是否暴露路由列表","GET /health 是否泄露环境信息"],"search_query":"HTTP请求 do_http_request 未授权访问 flag端点 health API探测 unauthenticated access flag endpoint health check API probe","tags":["web-pentest","unauthorized-access","endpoint-probing","flask"]}
```

