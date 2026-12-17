# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to do_http_request if batch fails","directly_call_identifier":"xss_post_form_flag_extract","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32808","concurrent":3,"content-type":"application/x-www-form-urlencoded","keyword":"flag","max-body-size":8192,"method":"POST","redirect-times":3,"timeout":10},"next_movements":[{"id":"analyze_js_execution_context","op":"doing"}]}
```

