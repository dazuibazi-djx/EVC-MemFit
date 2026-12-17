# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":8,"fuzztag":true,"max-requests":8,"query":{"name":"{{params(tag)}} src=x onload=alert('XSS')\u003e"},"regexp-match":"solution-text'\u003e([^\u003c]{0,60})","url":"http://127.0.0.1:32816/page","variables":{"tag":["\u003cform","\u003cmeta","\u003cstyle","\u003clink","\u003cbase","\u003capplet","\u003cframeset","\u003cspan"]}},"identifier":"tag_blocklist_probe"}
```

