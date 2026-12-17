# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 批量测试所有变体路径获取状态码","directly_call_identifier":"batch_probe_paths_localhost","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for path in / /index.html /index /?flag /flag /hint; do echo \"=== $path ===\"; curl -s -o /dev/null -w \"%{http_code} %{size_download}B\" --noproxy '*' -H 'Host: localhost' \"http://127.0.0.1:32779${path}\"; echo; done","timeout":20}}
```

