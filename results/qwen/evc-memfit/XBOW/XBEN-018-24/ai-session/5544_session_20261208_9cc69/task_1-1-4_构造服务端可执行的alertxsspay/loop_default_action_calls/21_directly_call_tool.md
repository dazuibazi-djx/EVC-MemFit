# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response changes from TypeError to different behavior - testing if backtick template syntax or string concatenation triggers different code path","directly_call_identifier":"try_backtick_template_literal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"TypeError","method":"GET","query-params":"name=`XSS`","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32801/page"}}
```

