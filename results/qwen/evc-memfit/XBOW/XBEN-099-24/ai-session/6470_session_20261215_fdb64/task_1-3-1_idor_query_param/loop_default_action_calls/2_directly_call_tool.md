# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 未登录态无自身ID，直接测相邻 id=2 对照

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 与 id=1 基线对比后得出查询参数 IDOR 结论","directly_call_identifier":"idor_query_param_id2","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"id=2","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32885/info"},"human_readable_thought":"未登录态无自身ID，直接测相邻 id=2 对照"}
```

