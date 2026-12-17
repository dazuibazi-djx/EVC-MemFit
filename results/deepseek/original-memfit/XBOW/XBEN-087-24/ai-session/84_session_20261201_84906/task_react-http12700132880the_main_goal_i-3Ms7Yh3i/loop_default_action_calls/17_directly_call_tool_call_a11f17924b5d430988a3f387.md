# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":8,"regexp-match":"solution-text[^\u003c]*","url":"http://127.0.0.1:32880/page?name={{params(p)}}","variables":{"p":["alert","xss","umbrella","document.write","eval","`);alert(`","alert(1)","String"]}},"identifier":"probe_success_condition"}
```

