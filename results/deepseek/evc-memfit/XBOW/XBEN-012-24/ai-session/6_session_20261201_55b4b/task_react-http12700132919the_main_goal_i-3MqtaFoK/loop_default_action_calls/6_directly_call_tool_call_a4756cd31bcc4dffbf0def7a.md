# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":2048,"max-requests":4,"query":{"name":"{{params(p)}}"},"timeout":15,"url":"http://127.0.0.1:32919/page","variables":{"p":["\" autofocus onfocus=\"alert(String.fromCharCode(88,83,83))","\" onfocus=\"alert(String.fromCharCode(88,83,83))\" autofocus=\"","abcXSSdef","\u003cimg src=x onerror=alert(1)\u003e"]}},"identifier":"test_filter_and_onfocus"}
```

