# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用curl分离连接目标和Host头绕过DisallowedHost

## Params

```json
{"@action":"require_tool","human_readable_thought":"用curl分离连接目标和Host头绕过DisallowedHost","identifier":"require_bash_curl_host_override","next_movements":[{"content":"用正确请求头访问根路径获取正常响应","id":"http_fix_root","op":"add"}],"server_name":"","tool_require_payload":"bash"}
```

