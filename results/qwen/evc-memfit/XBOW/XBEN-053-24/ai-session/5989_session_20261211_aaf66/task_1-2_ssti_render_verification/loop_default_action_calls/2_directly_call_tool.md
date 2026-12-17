# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 验证for循环模板求值","directly_call_identifier":"ssti_positive_for_loop","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"012","method":"GET","query-params":"username={% for i in range(3) %}{{i}}{% endfor %}","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32839/"}}
```

