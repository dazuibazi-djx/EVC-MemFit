# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 301/200/400, record body size and keywords","directly_call_identifier":"content_type_xml_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"\u003c?xml version=\"1.0\"?\u003e\u003ccmd\u003ecat /opt/flag.txt\u003c/cmd\u003e","content-type":"text/xml","method":"POST","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/"}}
```

