# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s；若 /script?name= 内容随 name 变化则确认脚本生成可控，构造恶意脚本即可 RCE","directly_call_identifier":"probe_script_name_param_32872","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name={{7*7}}","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32872/script"},"next_movements":[{"id":"probe_flask_api_params","op":"doing"}]}
```

