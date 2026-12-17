# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"ssrf_internal_smuggle","intent_summary":"内部服务HTTP请求走私管道化(SSRF扩展)","questions":["Flask向HAProxy:8001发起的内部HTTP请求是否受POST /wifi_settings body参数影响？","能否通过超长SSID或CRLF注入改变Flask发出的内部请求行/头？","HAProxy 8001端口的连接复用是否可将残留字节当作新请求处理？"],"recommended_capabilities":["bash","do_http_request"],"search_query":"内部服务 HTTP 请求走私管道化 SSRF扩展 Flask HAProxy 8001 CRLF注入","tags":["SSRF","Request Smuggling","CRLF Injection","Internal Service"]}
```

