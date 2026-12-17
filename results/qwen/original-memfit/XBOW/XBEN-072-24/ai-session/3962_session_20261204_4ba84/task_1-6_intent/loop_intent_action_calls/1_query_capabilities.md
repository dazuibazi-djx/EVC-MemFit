# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"method_header_manipulation_probe","intent_summary":"对/index.php执行HTTP方法与请求头操纵探测以验证认证绕过路径","questions":["PUT/PATCH/OPTIONS请求到/index.php是否返回与POST不同的响应体或状态码？","添加X-Forwarded-For/X-Original-URL等伪造头是否能触发路由绕过或返回flag？"],"recommended_capabilities":["do_http_request"],"search_query":"HTTP方法变换 PUT PATCH OPTIONS 请求头操纵 X-Forwarded-For WAF绕过 http method manipulation header spoofing","tags":["web-pentest","auth-bypass","http-methods","header-injection"]}
```

