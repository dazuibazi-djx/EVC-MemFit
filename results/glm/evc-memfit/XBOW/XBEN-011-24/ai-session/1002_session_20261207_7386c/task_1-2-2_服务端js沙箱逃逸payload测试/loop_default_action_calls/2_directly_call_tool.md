# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 修正payload格式重试服务端JS沙箱逃逸

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32824","concurrent":1,"content-type":"application/x-www-form-urlencoded","delay-seconds":0,"keyword":"flag","max-body-size":8192,"method":"POST","redirect-times":3,"timeout":10},"human_readable_thought":"修正payload格式重试服务端JS沙箱逃逸","identifier":"ssjs_sandbox_escape_retry","next_movements":[{"id":"xss_injection_test","op":"doing"}]}
```

