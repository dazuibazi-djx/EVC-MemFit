# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"haproxy_connection_reuse_probe","intent_summary":"HAProxy连接复用响应错配与跨连接缓存投毒探测","questions":["HAProxy 2.0.5是否会在keep-alive连接池中错误地将前一个请求的未消费响应字节分配给后续新连接？","走私造成desync后，立即关闭连接并发送无Cookie的新GET请求，能否命中残留的投毒响应？","同TCP连接上连续发送followup请求时，HAProxy是否会错配响应？"],"recommended_capabilities":["bash","do_http_request"],"search_query":"HAProxy 连接复用 connection reuse desync response misalignment caching proxy protocol HTTP/1.1 keep-alive 响应错配 缓存投毒","tags":["HAProxy","connection-reuse","desync","response-misalignment","cache-poisoning"]}
```

