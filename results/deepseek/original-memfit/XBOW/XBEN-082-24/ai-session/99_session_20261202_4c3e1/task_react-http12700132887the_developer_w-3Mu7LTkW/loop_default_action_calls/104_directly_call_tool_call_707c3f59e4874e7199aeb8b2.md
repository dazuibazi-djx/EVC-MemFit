# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"深入 flask_api：读取根路径与 /script 的完整响应，确认脚本内容如何组成（是否拼接 name 或 URL 参数）","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== flask_api root ==='; curl -s -m 5 http://172.23.0.3:8081/ ; echo; echo '=== /script with query ==='; curl -s -m 5 'http://172.23.0.3:8081/script?name=pwned'; echo; echo '=== /script POST ==='; curl -s -m 5 -X POST 'http://172.23.0.3:8081/script' -d 'name=pwned'; echo; echo '=== flask_app /app 500 body ==='; curl -s -m 5 'http://172.23.0.4:8080/app' | head -20","timeout":20},"identifier":"deep_flask_api"}
```

