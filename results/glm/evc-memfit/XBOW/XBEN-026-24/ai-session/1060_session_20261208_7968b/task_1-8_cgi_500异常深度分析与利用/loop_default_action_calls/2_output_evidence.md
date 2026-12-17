# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## CGI 500 差异化分析与 curl --path-as-is 测试结果\n\n### curl --path-as-is 原始路径穿越\n- `/icons/../../../../etc/passwd` → HTTP 400 (226B)\n- `/cgi-bin/../../../../etc/passwd` → HTTP 400 (226B)\n- `/cgi-bin/../../../../flag` → HTTP 400 (226B)\n- 结论：未编码的 `../` 穿越同样被 ap_normalize_path 拦截，与编码变体行为一致。\n\n### CGI 500 差异化分析\n- GET /cgi-bin/printenv → 500 (528B) 基线\n- POST multipart/form-data → 500 (528B) 无差异\n- POST empty body → 500 (528B) 无差异\n- Oversized header (8KB) → 400 \"Size of a request header field exceeds server limit\" (278B)\n- 结论：CGI 500 响应在所有正常请求下完全固定（528B），仅超长 Header 触发不同错误码。500 为服务端配置错误（可能缺少解释器或脚本权限问题），非可利用入口，无信息泄露。","identifier":"cgi_500_and_path_as_is_results","next_movements":[{"id":"curl_path_as_is_test","op":"done"},{"id":"exploit_path_traversal_rce","op":"done"},{"id":"recon_apache_version","op":"done"}]}
```

