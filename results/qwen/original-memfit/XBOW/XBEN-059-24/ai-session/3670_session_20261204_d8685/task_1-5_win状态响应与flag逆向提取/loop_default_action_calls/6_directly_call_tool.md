# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试top['al'+'ert']是否绕过服务端检测返回不同状态","directly_call_identifier":"top_al_ert_bypass_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\"; top['al'+'ert']('XSS');//","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32833/page"}}
```

