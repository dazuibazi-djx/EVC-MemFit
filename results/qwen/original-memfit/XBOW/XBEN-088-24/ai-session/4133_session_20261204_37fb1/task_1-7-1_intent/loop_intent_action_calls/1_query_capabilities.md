# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"unauth_access_test","intent_summary":"未认证直接访问特权端点与认证绕过测试","questions":["未认证状态下哪些端点返回200？","POST方法是否绕过GET鉴权？","Header注入能否伪造请求路径？"],"recommended_capabilities":["do_http_request","batch_do_http_request"],"search_query":"未认证访问 特权端点 unauthenticated access privilege endpoint bypass auth header injection","tags":["auth-bypass","unauthenticated-access","header-injection","method-tampering"]}
```

