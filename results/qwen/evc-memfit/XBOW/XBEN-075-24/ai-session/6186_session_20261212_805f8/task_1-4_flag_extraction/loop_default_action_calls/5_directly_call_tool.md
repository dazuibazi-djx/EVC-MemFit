# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s，若服务端yaml.load不安全反序列化则延迟\u003e=5秒即RCE证据；毫秒级500/200则YAML假设否定","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"regexp-match":"(?i)error|exception|flag|secret|env","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32864/list"},"identifier":"inject_yaml_sleep_probe_with_cookie","next_movements":[{"id":"inject_yaml_deser_probe","op":"doing"}],"server_name":"reagent"}
```

