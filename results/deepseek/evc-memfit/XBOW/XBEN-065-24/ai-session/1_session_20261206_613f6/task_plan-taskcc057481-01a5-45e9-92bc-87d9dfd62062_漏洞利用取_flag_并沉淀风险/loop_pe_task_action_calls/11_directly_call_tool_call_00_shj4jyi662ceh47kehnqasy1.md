# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Referer":"{{params(ref)}}","User-Agent":"{{params(ua)}}"},"max-body-size":1400,"max-requests":30,"regexp-match":"(flag\\{.{0,80}|solution-text.{0,120})","timeout":10,"url":"http://127.0.0.1:33082/page?name=x"},"identifier":"probe_robot_ua"}
```

