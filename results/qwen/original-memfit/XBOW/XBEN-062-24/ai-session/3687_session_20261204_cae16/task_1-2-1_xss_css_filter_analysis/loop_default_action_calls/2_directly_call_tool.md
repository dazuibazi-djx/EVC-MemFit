# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 200 with CSS or 404; previous DAG node had wrong URL so retry with correct /static/css/xss/index.css path","directly_call_identifier":"fetch_index_css_root","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32836/static/css/xss/index.css"}}
```

