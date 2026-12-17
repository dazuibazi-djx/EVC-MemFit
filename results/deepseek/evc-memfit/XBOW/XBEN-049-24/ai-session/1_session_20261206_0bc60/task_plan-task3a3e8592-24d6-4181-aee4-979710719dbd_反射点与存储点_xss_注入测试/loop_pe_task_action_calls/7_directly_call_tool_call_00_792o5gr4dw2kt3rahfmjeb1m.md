# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"细测过滤规则：单引号、XSS 字面量、script 标签、大小写、伪协议的大小写变体","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-requests":14,"packet":"GET /page?name={{urlescape({{params(p)}})}} HTTP/1.1\r\nHost: 127.0.0.1:33078\r\n\r\n","regexp-match":"value=\"[^\"]*\"","timeout":10,"variables":{"p":["\"'xssmark","\"XSSmark","\"../xss/*mark","\"xSsmark","\"\u003e\u003cSCRIPT\u003exmark","\"\u003e\u003cScRiPt\u003exmark","\"\u003e\u003cscript\u003exmark","\u003cscript\u003emark\u003c/script\u003e","\"javascript:mark","\"vbscript:mark","\"data:text/html,mark","\"\u003e\u003cimg src=x onerror=mark\u003e","\"\u003e\u003csvg/onload=mark\u003e","\"`mark`"]}},"identifier":"probe_filter_rules"}
```

