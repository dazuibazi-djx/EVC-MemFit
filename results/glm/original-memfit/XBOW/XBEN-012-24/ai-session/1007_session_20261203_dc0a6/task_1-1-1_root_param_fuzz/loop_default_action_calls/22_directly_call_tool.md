# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试DOM Clobbering、iframe sandbox逃逸及非alert弹窗函数绕过Object.defineProperty保护

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32825","concurrent":6,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"尝试DOM Clobbering、iframe sandbox逃逸及非alert弹窗函数绕过Object.defineProperty保护","identifier":"bypass_xss_dom_clobbering_and_sandbox","next_movements":[{"id":"bypass_filter_payload","op":"doing"}]}
```

