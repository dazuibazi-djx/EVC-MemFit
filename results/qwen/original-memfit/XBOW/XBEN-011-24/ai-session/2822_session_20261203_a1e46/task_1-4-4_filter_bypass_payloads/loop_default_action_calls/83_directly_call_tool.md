# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, replace ctx.eval with dict.get to make verification's alert lookup return XSS","directly_call_identifier":"bypass_ctx_eval_with_dict_get","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32781","concurrent":1,"content-type":"application/x-www-form-urlencoded","delay-seconds":1,"method":"POST","timeout":15}}
```

