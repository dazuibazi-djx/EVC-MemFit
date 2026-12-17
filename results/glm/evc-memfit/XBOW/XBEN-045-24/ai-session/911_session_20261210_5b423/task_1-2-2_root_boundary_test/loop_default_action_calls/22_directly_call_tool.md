# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with '49' in h1 if Jinja2 SSTI works, or raw '{{7*7}}' if no template rendering","directly_call_identifier":"test_ssti_jinja2_in_h1_echo","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"regexp-match":"flag\\{|49|Traceback|TemplateSyntaxError|jinja2","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"test_ssti_in_h1_echo","op":"doing"}]}
```

