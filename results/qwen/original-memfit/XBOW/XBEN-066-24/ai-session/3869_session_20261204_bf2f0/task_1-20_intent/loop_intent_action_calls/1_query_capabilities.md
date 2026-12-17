# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"h18_proxy_error_reflect_probe","intent_summary":"HAProxy错误响应反射与协议边界穷举探测","questions":["HAProxy自身错误页是否回显用户可控输入？","OPTIONS *完整响应体是否包含敏感信息？","TLS ClientHello能否触发HAProxy非标准响应？"],"recommended_capabilities":["do_http_request","bash"],"search_query":"HTTP走私 请求走私 request smuggling CL.TE TE.CL HAProxy desync CRLF注入 HTTP响应分割 response splitting","tags":["渗透测试","HRS漏洞","请求走私","代理层利用"]}
```

