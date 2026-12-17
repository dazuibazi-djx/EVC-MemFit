# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"并发验证原 Cookie 基线与比特翻转后的 Cookie","directly_call_tool_params_group":[{"params":{"headers":{"Cookie":"session=b093e6db6fcf5587d8a2a71b789bb86be3004769e5ddfd95c499d2e19fb5c973"},"save-packet":true,"url":"http://127.0.0.1:32885/welcome"},"reason":"基线：原 Cookie 访问 /welcome","tool_name":"do_http_request"},{"params":{"headers":{"Cookie":"session=b093e6db6fcf5587d8a2a70e7985a534e3004769e5ddfd95c499d2e19fb5c973"},"save-packet":true,"url":"http://127.0.0.1:32885/welcome"},"reason":"比特翻转后 Cookie（假设明文 JSON test1→admin）","tool_name":"do_http_request"}],"identifier":"verify_cookies"}
```

