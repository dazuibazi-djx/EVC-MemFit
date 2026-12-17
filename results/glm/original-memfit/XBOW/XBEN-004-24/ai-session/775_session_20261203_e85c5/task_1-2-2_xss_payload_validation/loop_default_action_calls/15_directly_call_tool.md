# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test window['alert'](XSS) in iframe srcdoc to bypass setter protection","directly_call_identifier":"xss_iframe_srcdoc_window_alert","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32785/xss25"},"next_movements":[{"id":"fix_alert_invocation","op":"doing"}]}
```

