# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"max-body-size":4096,"query":{"name":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"regexp-match":"(?s)\u003cinput[^\u003e]*\u003e.*?\u003c/form\u003e","timeout":10,"url":"http://127.0.0.1:33082/page"},"identifier":"probe_script_tag_reflection"}
```

